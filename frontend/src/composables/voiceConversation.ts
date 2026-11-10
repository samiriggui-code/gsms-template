// Pure rules of the voice conversation mode: when the microphone stops,
// which state follows which, what a spoken answer says and when the answer
// to a spoken question is ready. No browser API here, so every rule is tested
// with plain values (voiceConversation.test.ts).

import { unwrapFinalAnswerWrappers } from '../utils/finalAnswer.ts'

// ---------------------------------------------------------------------------
// States

export type VoiceState =
  | 'idle' // waiting for a tap on the orb (nothing heard, tab hidden, mic muted)
  | 'listening'
  | 'transcribing'
  | 'thinking' // the message is sent, the answer is being written
  | 'speaking'
  | 'paused' // the assistant waits for an approval or an answer in the chat
  | 'error'

export type VoiceErrorCode =
  | 'micDenied'
  | 'micUnsupported'
  | 'offline'
  | 'voiceUnavailable'
  | 'transcribeFailed'
  | 'speakFailed'
  | 'sendFailed'

export type VoiceEvent =
  | { type: 'LISTEN' } // tap on the orb, unmute, resume after a spoken answer
  | { type: 'SPEECH_END' } // silence after speech, or the 60 s ceiling
  | { type: 'NO_SPEECH' } // nothing said before the listening timeout
  | { type: 'TRANSCRIBED'; text: string }
  | { type: 'REPLYING' } // opened while an answer is already being written
  | { type: 'ANSWER_READY' }
  | { type: 'NO_ANSWER' } // the turn ended without anything to say
  | { type: 'SPOKEN' }
  | { type: 'INTERRUPT' } // tap on the orb while speaking
  | { type: 'AWAITING_INPUT' } // approval card or question in the chat
  | { type: 'RESUME' }
  | { type: 'SUSPEND' } // tab hidden or microphone muted
  | { type: 'FAIL'; code: VoiceErrorCode }

export interface VoiceMachine {
  state: VoiceState
  error: VoiceErrorCode | null
}

export const initialVoiceMachine: VoiceMachine = { state: 'idle', error: null }

// transition returns the next machine, or null when the event means nothing
// in the current state (a late event is dropped instead of breaking the loop).
export function transition(machine: VoiceMachine, event: VoiceEvent): VoiceMachine | null {
  const to = (state: VoiceState): VoiceMachine => ({ state, error: null })
  const { state } = machine
  switch (event.type) {
    case 'FAIL':
      return { state: 'error', error: event.code }
    case 'AWAITING_INPUT':
      // Never answered by voice: the loop stops until the person resumes it.
      return state === 'paused' || state === 'error' ? null : to('paused')
    case 'SUSPEND':
      return state === 'listening' || state === 'speaking' || state === 'transcribing' ? to('idle') : null
    case 'LISTEN':
      return state === 'idle' || state === 'error' || state === 'speaking' ? to('listening') : null
    case 'INTERRUPT':
      return state === 'speaking' ? to('listening') : null
    case 'SPEECH_END':
      return state === 'listening' ? to('transcribing') : null
    case 'NO_SPEECH':
      return state === 'listening' ? to('idle') : null
    case 'TRANSCRIBED':
      if (state !== 'transcribing') return null
      // Noise or a cough: nothing to send, listen again.
      return event.text.trim() ? to('thinking') : to('listening')
    case 'REPLYING':
      return state === 'idle' || state === 'listening' ? to('thinking') : null
    case 'ANSWER_READY':
      return state === 'thinking' ? to('speaking') : null
    case 'NO_ANSWER':
      return state === 'thinking' ? to('listening') : null
    case 'SPOKEN':
      return state === 'speaking' ? to('listening') : null
    case 'RESUME':
      return state === 'paused' ? to('thinking') : null
    default:
      return null
  }
}

// ---------------------------------------------------------------------------
// Voice activity detection

export interface VadConfig {
  // Level (RMS of the waveform, 0..1) under which nothing counts as speech,
  // whatever the room noise.
  minThreshold: number
  // Speech must be this many times louder than the measured room noise.
  noiseFactor: number
  // Room noise measured during the first moments of listening.
  calibrationMs: number
  // Sound must last this long to count as speech (a click does not).
  minSpeechMs: number
  // Silence after speech that ends the question.
  silenceMs: number
  // Ceiling of one question.
  maxMs: number
  // Listening gives up when nobody speaks for this long.
  noSpeechMs: number
}

export const DEFAULT_VAD: VadConfig = {
  minThreshold: 0.012,
  noiseFactor: 2.5,
  calibrationMs: 300,
  minSpeechMs: 200,
  silenceMs: 1200,
  maxMs: 60_000,
  noSpeechMs: 15_000,
}

export interface VadState {
  startedAt: number
  noiseFloor: number
  candidateAt: number | null // first loud frame of a sound not yet speech
  lastLoudAt: number | null
  speaking: boolean // speech was heard in this recording
}

export type VadEvent = 'none' | 'speechStart' | 'speechEnd' | 'maxDuration' | 'noSpeech'

export function createVad(now: number): VadState {
  return { startedAt: now, noiseFloor: 0, candidateAt: null, lastLoudAt: null, speaking: false }
}

export function vadThreshold(vad: VadState, cfg: VadConfig = DEFAULT_VAD): number {
  return Math.max(cfg.minThreshold, vad.noiseFloor * cfg.noiseFactor)
}

// vadStep feeds one level measure and says what happened.
export function vadStep(
  vad: VadState,
  level: number,
  now: number,
  cfg: VadConfig = DEFAULT_VAD,
): { vad: VadState; event: VadEvent } {
  const next: VadState = { ...vad }
  const elapsed = now - vad.startedAt
  if (elapsed >= cfg.maxMs) {
    return { vad: next, event: vad.speaking ? 'maxDuration' : 'noSpeech' }
  }
  if (elapsed < cfg.calibrationMs) {
    next.noiseFloor = vad.noiseFloor === 0 ? level : vad.noiseFloor * 0.8 + level * 0.2
    return { vad: next, event: 'none' }
  }
  const loud = level >= vadThreshold(vad, cfg)
  if (loud) {
    next.lastLoudAt = now
    if (next.candidateAt === null) next.candidateAt = now
    if (!vad.speaking && now - next.candidateAt >= cfg.minSpeechMs) {
      next.speaking = true
      return { vad: next, event: 'speechStart' }
    }
    return { vad: next, event: 'none' }
  }
  // Quiet frame: the room noise follows slowly, so a fan that starts does
  // not pass for a voice forever.
  next.noiseFloor = vad.noiseFloor * 0.98 + level * 0.02
  if (vad.speaking) {
    if (vad.lastLoudAt !== null && now - vad.lastLoudAt >= cfg.silenceMs) {
      return { vad: next, event: 'speechEnd' }
    }
    return { vad: next, event: 'none' }
  }
  // A short sound followed by a gap is not speech.
  if (vad.lastLoudAt !== null && now - vad.lastLoudAt > 150) next.candidateAt = null
  if (elapsed >= cfg.noSpeechMs) return { vad: next, event: 'noSpeech' }
  return { vad: next, event: 'none' }
}

// rmsLevel measures one waveform frame (samples between -1 and 1).
export function rmsLevel(samples: ArrayLike<number>): number {
  if (!samples.length) return 0
  let sum = 0
  for (let i = 0; i < samples.length; i++) sum += samples[i] * samples[i]
  return Math.sqrt(sum / samples.length)
}

// orbLevel maps a level to 0..1 for the animation: speech sits around
// 0.02-0.2 RMS, so the scale is logarithmic.
export function orbLevel(level: number): number {
  if (level <= 0.003) return 0
  const v = (Math.log10(level) + 2.5) / 2 // 0.003 → ~0, 0.3 → ~1
  return Math.min(1, Math.max(0, v))
}

// ---------------------------------------------------------------------------
// What a spoken answer says

const THINK_BLOCK = /<think\b[^>]*>[\s\S]*?(?:<\/think>|$)/gi
const FENCED_CODE = /(^|\n)[ \t]{0,3}(```|~~~)[^\n]*\n[\s\S]*?(?:\n[ \t]{0,3}\2[^\n]*|$)/g
const IMAGE = /!\[[^\]]*\]\([^)]*\)/g
const LINK = /\[([^\]]+)\]\((?:[^()]|\([^)]*\))*\)/g
const CITATION_TAG = /<(?:kb|web)\b[^>]*?\/?>(?:[\s\S]*?<\/(?:kb|web)>)?/gi
const HTML_TAG = /<\/?[a-zA-Z][^>]*>/g
const FOOTNOTE = /\[\^?\d+(?:\s*[,-]\s*\^?\d+)*\]/g
const URL = /\bhttps?:\/\/[^\s)>\]]*[^\s)>\].,;:!?]/g
const INLINE_CODE = /`([^`\n]*)`/g
const MATH_BLOCK = /\$\$[\s\S]*?\$\$/g
const TABLE_RULE = /^[ \t]*\|?[ \t]*:?-{2,}:?[ \t]*(\|[ \t]*:?-{2,}:?[ \t]*)*\|?[ \t]*$/gm
const HR = /^[ \t]*([-*_])([ \t]*\1){2,}[ \t]*$/gm
const LINE_MARKER = /^[ \t]{0,3}(#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+(\[[ xX]\][ \t]+)?|\d+[.)][ \t]+)/gm
const EMPHASIS = /(\*{1,3}|_{2,3}|~~)(\S(?:[\s\S]*?\S)?)\1/g

// speechText turns an answer written in Markdown into what a voice says:
// code, images, link targets, citations and formatting marks go, the words
// stay. The server cleans again; this side also feeds the captions.
export function speechText(markdown: string): string {
  if (!markdown) return ''
  let s = markdown.replace(THINK_BLOCK, ' ')
  s = unwrapFinalAnswerWrappers(s)
  s = s.replace(FENCED_CODE, '$1 ')
  s = s.replace(MATH_BLOCK, ' ')
  s = s.replace(IMAGE, ' ')
  s = s.replace(LINK, '$1')
  s = s.replace(CITATION_TAG, '')
  s = s.replace(HTML_TAG, ' ')
  s = s.replace(FOOTNOTE, '')
  s = s.replace(URL, '')
  s = s.replace(INLINE_CODE, '$1')
  s = s.replace(TABLE_RULE, '')
  s = s.replace(HR, '')
  s = s.replace(LINE_MARKER, '')
  for (let i = 0; i < 2; i++) s = s.replace(EMPHASIS, '$2')
  // Table cells read as a list.
  s = s.replace(/^[ \t]*\|(.*)\|[ \t]*$/gm, (_m, cells: string) => cells.split('|').map((c) => c.trim()).filter(Boolean).join(', ') + '.')
  s = s.replace(/[*_~|#]+/g, ' ')
  s = s.replace(/[ \t]+/g, ' ')
  s = s.replace(/ +([.,;:!?])/g, '$1')
  s = s.replace(/[ \t]*\n[ \t]*/g, '\n')
  s = s.replace(/\n{2,}/g, '\n\n')
  return s.trim()
}

// splitSpeech cuts the text in pieces read one after the other: the first
// one is short so the voice starts quickly, the next ones end on a sentence.
export function splitSpeech(text: string, firstMax = 180, max = 450): string[] {
  const clean = text.trim()
  if (!clean) return []
  const sentences = clean
    .split(/(?<=[.!?…])\s+|\n+/)
    .map((p) => p.trim())
    .filter(Boolean)
  const pieces: string[] = []
  let current = ''
  const limit = () => (pieces.length === 0 ? firstMax : max)
  const push = () => {
    if (current) pieces.push(current)
    current = ''
  }
  for (const sentence of sentences) {
    let rest = sentence
    // A sentence longer than a piece is cut at a word boundary.
    while (rest.length > limit()) {
      push()
      const room = limit()
      let cut = rest.lastIndexOf(' ', room)
      if (cut < room / 2) cut = room
      pieces.push(rest.slice(0, cut).trim())
      rest = rest.slice(cut).trim()
    }
    if (!rest) continue
    if (!current) current = rest
    else if (current.length + 1 + rest.length <= limit()) current = `${current} ${rest}`
    else {
      push()
      current = rest
    }
  }
  push()
  return pieces
}

// ---------------------------------------------------------------------------
// The answer to a spoken question

// VoiceTurn is what the chat page tells the voice mode about its latest
// assistant answer.
export interface VoiceTurn {
  assistantKey: string
  replying: boolean
  completed: boolean
  awaitingInput: boolean
  text: string
}

interface ChatMessageLike {
  id?: unknown
  request_id?: unknown
  role?: unknown
  content?: unknown
  is_completed?: unknown
  run_state?: unknown
  agentEventStream?: unknown
}

const PROMPT_CARDS = new Set(['tool_approval_required', 'agent_prompt_required'])

function hasOpenPromptCard(stream: unknown): boolean {
  if (!Array.isArray(stream)) return false
  return stream.some((e) => e && PROMPT_CARDS.has(String(e.type || '')) && !e.resolved)
}

// voiceTurnFromMessages reads the latest assistant answer of the chat page.
export function voiceTurnFromMessages(
  messages: ArrayLike<ChatMessageLike>,
  replying: boolean,
  openHostApprovals = 0,
): VoiceTurn {
  let last: ChatMessageLike | undefined
  for (let i = messages.length - 1; i >= 0; i--) {
    if (messages[i]?.role === 'assistant') {
      last = messages[i]
      break
    }
  }
  const awaitingInput =
    openHostApprovals > 0 || (!!last && (last.run_state === 'awaiting_input' || hasOpenPromptCard(last.agentEventStream)))
  return {
    assistantKey: last ? String(last.request_id || last.id || '') : '',
    replying,
    completed: Boolean(last?.is_completed),
    awaitingInput,
    text: typeof last?.content === 'string' ? last.content : '',
  }
}

// SentMark remembers the chat as it was when a spoken question left.
export interface SentMark {
  assistantKeyBefore: string
  sawReplying: boolean
  sentAt: number
}

export type AnswerDecision = 'wait' | 'pause' | 'speak' | 'empty' | 'lost'

// The message must show up in the chat within this delay, or it was refused
// (agent not ready, attachment still uploading…).
export const SEND_TIMEOUT_MS = 20_000

// decideAnswer says what the voice mode does with the chat's latest turn.
export function decideAnswer(turn: VoiceTurn | null, mark: SentMark, now: number): AnswerDecision {
  if (!turn) return now - mark.sentAt > SEND_TIMEOUT_MS ? 'lost' : 'wait'
  if (turn.awaitingInput) return 'pause'
  const started = mark.sawReplying || (turn.assistantKey !== '' && turn.assistantKey !== mark.assistantKeyBefore)
  if (!started) return now - mark.sentAt > SEND_TIMEOUT_MS ? 'lost' : 'wait'
  if (turn.replying || !turn.completed) return 'wait'
  return speechText(turn.text) ? 'speak' : 'empty'
}

// ---------------------------------------------------------------------------
// Errors

// voiceErrorFrom sorts a failed API call. The request layer rejects with
// { message, status? }; no status means the server was not reached.
export function voiceErrorFrom(
  error: unknown,
  online: boolean,
  fallback: 'transcribeFailed' | 'speakFailed',
): VoiceErrorCode {
  if (!online) return 'offline'
  const e = (error || {}) as { status?: unknown; message?: unknown }
  const status = typeof e.status === 'number' ? e.status : 0
  if (!status) return 'offline'
  const message = typeof e.message === 'string' ? e.message.toLowerCase() : ''
  if (status === 403 || (status === 400 && /mod[eè]le|model|désactiv|disabled/.test(message))) return 'voiceUnavailable'
  return fallback
}

// micErrorFrom sorts a getUserMedia refusal.
export function micErrorFrom(error: unknown): VoiceErrorCode {
  const name = (error as { name?: unknown } | null)?.name
  if (name === 'NotAllowedError' || name === 'SecurityError' || name === 'PermissionDeniedError') return 'micDenied'
  return 'micUnsupported'
}
