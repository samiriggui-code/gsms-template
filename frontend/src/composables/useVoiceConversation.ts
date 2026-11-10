import { computed, onBeforeUnmount, ref, shallowRef, watch, type ShallowRef } from 'vue'
import { speakText, transcribeDictation } from '@/api/voice'
import { stopSpeaking, useVoiceStatus } from './useVoice'
import {
  createVad,
  decideAnswer,
  initialVoiceMachine,
  micErrorFrom,
  orbLevel,
  speechText,
  splitSpeech,
  transition,
  vadStep,
  voiceErrorFrom,
  type SentMark,
  type VadState,
  type VoiceErrorCode,
  type VoiceEvent,
  type VoiceMachine,
  type VoiceTurn,
} from './voiceConversation'

// Voice conversation mode: one per page. The state lives in this module so
// it survives the move from the new-chat page to the conversation page that
// follows the first spoken question. The rules themselves are pure and
// tested in voiceConversation.ts.

const machine = ref<VoiceMachine>(initialVoiceMachine)
const active = ref(false)
const muted = ref(false)
// 0..1, drives the orb: microphone level while listening, voice level while
// speaking.
const level = ref(0)
// What was heard (while thinking) or what is being said (while speaking).
const caption = ref('')
// Server message shown under an error, when there is one.
const errorDetail = ref('')
// An answer that could not start on its own (tab hidden, autoplay refused):
// a tap on the orb plays it.
const pendingAnswer = ref('')
// Two chats can be on the page at once: the main one and the floating
// assistant. The button that was pressed decides which one the voice mode
// talks through; the other is left alone.
export type VoiceScope = 'page' | 'panel'
const scope = ref<VoiceScope>('page')
const turns: Record<VoiceScope, ShallowRef<VoiceTurn | null>> = {
  page: shallowRef<VoiceTurn | null>(null),
  panel: shallowRef<VoiceTurn | null>(null),
}
const turn = computed(() => turns[scope.value].value)

interface Sender {
  send: (text: string) => void
  restore: (text: string) => void
}
const senders: Record<VoiceScope, Sender | null> = { page: null, panel: null }
const turnOwners: Record<VoiceScope, symbol | null> = { page: null, panel: null }
const currentSender = () => senders[scope.value]
let mark: SentMark | null = null
let unsent = ''
let watchdog: ReturnType<typeof setInterval> | null = null
let orphanCheck: ReturnType<typeof setTimeout> | null = null

// Every listening or speaking run takes a number; stopping moves it on, so a
// late reply from the server is dropped instead of acted on.
let listenGen = 0
let speakGen = 0

let ctx: AudioContext | null = null
let player: HTMLAudioElement | null = null
let playerAnalyser: AnalyserNode | null = null
let playerURL = ''
let endPlayback: (() => void) | null = null
let raf = 0

interface Mic {
  stream: MediaStream
  source: MediaStreamAudioSourceNode
  analyser: AnalyserNode
  recorder: MediaRecorder
  chunks: Blob[]
  timer: ReturnType<typeof setInterval>
  vad: VadState
}
let mic: Mic | null = null

// Read when needed, so importing this module does not call the server.
const voiceStatus = () => useVoiceStatus().status.value

export const voiceConversationActive = computed(() => active.value)

function dispatch(event: VoiceEvent): boolean {
  const next = transition(machine.value, event)
  if (next) machine.value = next
  return next !== null
}

function fail(code: VoiceErrorCode, detail = '') {
  abortMic()
  stopPlayback()
  mark = null
  errorDetail.value = detail
  dispatch({ type: 'FAIL', code })
}

// ---------------------------------------------------------------------------
// Audio unlock: phones only let a page play sound from a tap. The tap that
// opens the mode creates the audio context and plays a silent sound on the
// element that will read every answer.

function isAppleTouch(): boolean {
  if (typeof navigator === 'undefined') return false
  return /iPad|iPhone|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
}

function silentWav(): Blob {
  const samples = 400
  const buffer = new ArrayBuffer(44 + samples)
  const view = new DataView(buffer)
  const write = (offset: number, text: string) => {
    for (let i = 0; i < text.length; i++) view.setUint8(offset + i, text.charCodeAt(i))
  }
  write(0, 'RIFF')
  view.setUint32(4, 36 + samples, true)
  write(8, 'WAVEfmt ')
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, 8000, true)
  view.setUint32(28, 8000, true)
  view.setUint16(32, 1, true)
  view.setUint16(34, 8, true)
  write(36, 'data')
  view.setUint32(40, samples, true)
  for (let i = 0; i < samples; i++) view.setUint8(44 + i, 128)
  return new Blob([buffer], { type: 'audio/wav' })
}

function unlockAudio() {
  if (!ctx) {
    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
    if (AC) {
      try {
        ctx = new AC()
      } catch {
        ctx = null
      }
    }
  }
  void ctx?.resume().catch(() => undefined)
  if (!player) {
    player = new Audio()
    player.preload = 'auto'
    player.setAttribute('playsinline', '')
    // Safari can silence an element routed through an audio context after an
    // interruption; there the orb follows the voice by itself instead.
    if (ctx && !isAppleTouch()) {
      try {
        const source = ctx.createMediaElementSource(player)
        playerAnalyser = ctx.createAnalyser()
        playerAnalyser.fftSize = 512
        source.connect(playerAnalyser)
        playerAnalyser.connect(ctx.destination)
      } catch {
        playerAnalyser = null
      }
    }
  }
  if (!playerURL && player.paused) {
    const url = URL.createObjectURL(silentWav())
    player.src = url
    void player
      .play()
      .catch(() => undefined)
      .finally(() => URL.revokeObjectURL(url))
  }
}

// ---------------------------------------------------------------------------
// Orb animation

function frameLevel(analyser: AnalyserNode, buf: Uint8Array<ArrayBuffer>): number {
  analyser.getByteTimeDomainData(buf)
  let sum = 0
  for (let i = 0; i < buf.length; i++) {
    const v = (buf[i] - 128) / 128
    sum += v * v
  }
  return Math.sqrt(sum / buf.length)
}

function animate() {
  cancelAnimationFrame(raf)
  const playerBuf = new Uint8Array(512)
  const step = (time: number) => {
    if (!active.value) {
      level.value = 0
      return
    }
    const state = machine.value.state
    if (state === 'speaking') {
      if (playerAnalyser && player && !player.paused) {
        level.value = level.value * 0.5 + orbLevel(frameLevel(playerAnalyser, playerBuf)) * 0.5
      } else if (player && !player.paused) {
        // No analysis available: a calm pulse that follows playback.
        level.value = 0.35 + 0.2 * Math.sin(time / 160) * Math.sin(time / 410)
      } else {
        level.value *= 0.9
      }
    } else if (state !== 'listening') {
      level.value *= 0.9
    }
    raf = requestAnimationFrame(step)
  }
  raf = requestAnimationFrame(step)
}

// ---------------------------------------------------------------------------
// Listening

function recorderMimeType(): string {
  const candidates = ['audio/webm;codecs=opus', 'audio/webm', 'audio/ogg;codecs=opus', 'audio/mp4']
  for (const type of candidates) {
    if (typeof MediaRecorder !== 'undefined' && MediaRecorder.isTypeSupported?.(type)) return type
  }
  return ''
}

function extensionFor(mime: string): string {
  if (mime.includes('ogg')) return 'ogg'
  if (mime.includes('mp4')) return 'm4a'
  return 'webm'
}

function releaseMic() {
  if (!mic) return
  clearInterval(mic.timer)
  try {
    mic.source.disconnect()
  } catch {
    /* already gone */
  }
  mic.stream.getTracks().forEach((track) => track.stop())
  mic = null
}

// abortMic drops the current recording without sending it.
function abortMic() {
  listenGen += 1
  if (!mic) return
  const { recorder } = mic
  recorder.ondataavailable = null
  recorder.onstop = null
  if (recorder.state !== 'inactive') recorder.stop()
  releaseMic()
}

export function voiceConversationSupported(): boolean {
  return (
    typeof window !== 'undefined' &&
    !!navigator.mediaDevices?.getUserMedia &&
    typeof MediaRecorder !== 'undefined' &&
    !!(window.AudioContext || (window as unknown as { webkitAudioContext?: unknown }).webkitAudioContext)
  )
}

async function startListening() {
  if (!active.value) return
  if (muted.value) {
    abortMic()
    machine.value = { state: 'idle', error: null }
    return
  }
  if (machine.value.state !== 'listening' && !dispatch({ type: 'LISTEN' })) return
  stopPlayback()
  caption.value = ''
  errorDetail.value = ''
  if (!voiceConversationSupported() || !ctx) {
    fail('micUnsupported')
    return
  }
  abortMic()
  const gen = listenGen
  let stream: MediaStream
  try {
    stream = await navigator.mediaDevices.getUserMedia({
      audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true },
    })
  } catch (error) {
    if (gen === listenGen && active.value) fail(micErrorFrom(error))
    return
  }
  if (gen !== listenGen || !active.value || machine.value.state !== 'listening' || !ctx) {
    stream.getTracks().forEach((track) => track.stop())
    return
  }
  void ctx.resume().catch(() => undefined)
  const source = ctx.createMediaStreamSource(stream)
  const analyser = ctx.createAnalyser()
  analyser.fftSize = 1024
  source.connect(analyser)
  const mime = recorderMimeType()
  let recorder: MediaRecorder
  try {
    recorder = mime ? new MediaRecorder(stream, { mimeType: mime }) : new MediaRecorder(stream)
  } catch {
    stream.getTracks().forEach((track) => track.stop())
    fail('micUnsupported')
    return
  }
  const chunks: Blob[] = []
  recorder.ondataavailable = (event) => {
    if (event.data.size > 0) chunks.push(event.data)
  }
  const buf = new Uint8Array(analyser.fftSize)
  const timer = setInterval(() => {
    if (!mic || gen !== listenGen) return
    const rms = frameLevel(analyser, buf)
    level.value = level.value * 0.4 + orbLevel(rms) * 0.6
    const out = vadStep(mic.vad, rms, performance.now())
    mic.vad = out.vad
    if (out.event === 'speechEnd' || out.event === 'maxDuration') finishRecording()
    else if (out.event === 'noSpeech') {
      abortMic()
      dispatch({ type: 'NO_SPEECH' })
    }
  }, 50)
  mic = { stream, source, analyser, recorder, chunks, timer, vad: createVad(performance.now()) }
  recorder.start()
}

// finishRecording sends what was said.
function finishRecording() {
  if (!mic) return
  const { recorder, chunks } = mic
  const gen = listenGen
  const type = recorder.mimeType || recorderMimeType() || 'audio/webm'
  clearInterval(mic.timer)
  if (!dispatch({ type: 'SPEECH_END' })) return
  recorder.onstop = () => {
    releaseMic()
    if (gen !== listenGen) return
    void transcribe(new Blob(chunks, { type }), type, gen)
  }
  if (recorder.state !== 'inactive') recorder.stop()
}

async function transcribe(blob: Blob, type: string, gen: number) {
  const max = voiceStatus()?.max_audio_bytes || 10 * 1024 * 1024
  if (blob.size === 0) {
    dispatch({ type: 'TRANSCRIBED', text: '' })
    void startListening()
    return
  }
  if (blob.size > max) {
    fail('transcribeFailed')
    return
  }
  let text = ''
  try {
    text = (await transcribeDictation(blob, `conversation.${extensionFor(type)}`)).trim()
  } catch (error: any) {
    if (gen !== listenGen || !active.value) return
    fail(voiceErrorFrom(error, navigator.onLine, 'transcribeFailed'), error?.message || '')
    return
  }
  if (gen !== listenGen || !active.value || machine.value.state !== 'transcribing') return
  dispatch({ type: 'TRANSCRIBED', text })
  if (!text) {
    void startListening()
    return
  }
  caption.value = text
  send(text)
}

// ---------------------------------------------------------------------------
// Sending and waiting for the answer

function send(text: string) {
  const sender = currentSender()
  if (!sender) {
    unsent = text
    fail('sendFailed')
    return
  }
  unsent = text
  mark = { assistantKeyBefore: turn.value?.assistantKey ?? '', sawReplying: false, sentAt: Date.now() }
  sender.send(text)
  startWatchdog()
}

function startWatchdog() {
  if (watchdog) return
  watchdog = setInterval(evaluate, 1000)
}

function stopWatchdog() {
  if (watchdog) clearInterval(watchdog)
  watchdog = null
}

// evaluate looks at the chat's latest turn: pause for an approval, speak the
// answer when it is complete, report a message that never left.
function evaluate() {
  if (!active.value) return
  const current = turn.value
  const state = machine.value.state
  if (current?.awaitingInput && state !== 'paused' && state !== 'error') {
    abortMic()
    stopPlayback()
    dispatch({ type: 'AWAITING_INPUT' })
    return
  }
  if (state !== 'thinking' || !mark) return
  if (current?.replying) {
    mark.sawReplying = true
    unsent = ''
  }
  const decision = decideAnswer(current, mark, Date.now())
  if (decision === 'wait' || decision === 'pause') return
  mark = null
  stopWatchdog()
  if (decision === 'lost') {
    fail('sendFailed')
    return
  }
  unsent = ''
  if (decision === 'empty') {
    dispatch({ type: 'NO_ANSWER' })
    void startListening()
    return
  }
  const text = current?.text || ''
  if (typeof document !== 'undefined' && document.hidden) {
    pendingAnswer.value = text
    machine.value = { state: 'idle', error: null }
    return
  }
  dispatch({ type: 'ANSWER_READY' })
  void speakAnswer(text)
}

// ---------------------------------------------------------------------------
// Speaking

function stopPlayback() {
  speakGen += 1
  if (player) {
    player.pause()
    player.removeAttribute('src')
  }
  if (playerURL) {
    URL.revokeObjectURL(playerURL)
    playerURL = ''
  }
  const end = endPlayback
  endPlayback = null
  end?.()
}

function playBlob(blob: Blob): Promise<void> {
  return new Promise((resolve, reject) => {
    if (!player) {
      reject(new Error('no player'))
      return
    }
    if (playerURL) URL.revokeObjectURL(playerURL)
    playerURL = URL.createObjectURL(blob)
    const done = () => {
      endPlayback = null
      resolve()
    }
    endPlayback = done
    player.onended = done
    player.onerror = () => {
      endPlayback = null
      reject(new Error('playback'))
    }
    player.src = playerURL
    void ctx?.resume().catch(() => undefined)
    player.play().catch((error) => {
      endPlayback = null
      reject(error)
    })
  })
}

async function speakAnswer(markdown: string) {
  stopPlayback()
  const gen = speakGen
  pendingAnswer.value = ''
  const pieces = splitSpeech(speechText(markdown))
  const fetchPiece = (text: string) => {
    const p = speakText(text)
    p.catch(() => undefined)
    return p
  }
  let next: Promise<Blob> | null = pieces.length ? fetchPiece(pieces[0]) : null
  for (let i = 0; i < pieces.length; i++) {
    let blob: Blob
    try {
      blob = await next!
    } catch (error: any) {
      if (gen !== speakGen || !active.value) return
      fail(voiceErrorFrom(error, navigator.onLine, 'speakFailed'), typeof error?.message === 'string' ? error.message : '')
      return
    }
    if (gen !== speakGen || !active.value) return
    next = i + 1 < pieces.length ? fetchPiece(pieces[i + 1]) : null
    caption.value = pieces[i]
    try {
      await playBlob(blob)
    } catch (error: any) {
      if (gen !== speakGen || !active.value) return
      if (error?.name === 'NotAllowedError') {
        // The browser wants a tap before playing: the orb offers it.
        pendingAnswer.value = pieces.slice(i).join(' ')
        machine.value = { state: 'idle', error: null }
        return
      }
      fail('speakFailed')
      return
    }
    if (gen !== speakGen || !active.value) return
  }
  if (gen !== speakGen || !active.value) return
  dispatch({ type: 'SPOKEN' })
  void startListening()
}

// ---------------------------------------------------------------------------
// Page events

function onVisibility() {
  if (!active.value || !document.hidden) return
  const state = machine.value.state
  if (state === 'listening' || state === 'speaking') {
    abortMic()
    stopPlayback()
    dispatch({ type: 'SUSPEND' })
  }
}

// ---------------------------------------------------------------------------
// Public actions (called from taps, so audio may start from them)

export function openVoiceConversation(target: VoiceScope = 'page') {
  if (active.value) return
  scope.value = target
  stopSpeaking()
  active.value = true
  muted.value = false
  caption.value = ''
  errorDetail.value = ''
  pendingAnswer.value = ''
  unsent = ''
  mark = null
  machine.value = initialVoiceMachine
  unlockAudio()
  document.addEventListener('visibilitychange', onVisibility)
  animate()
  const status = voiceStatus()
  if (!status?.dictation || !status?.read_aloud) {
    fail('voiceUnavailable')
    return
  }
  const current = turn.value
  if (current?.awaitingInput) {
    dispatch({ type: 'AWAITING_INPUT' })
    return
  }
  if (current?.replying) {
    // An answer is being written: read it when it ends, then listen.
    mark = { assistantKeyBefore: '', sawReplying: true, sentAt: Date.now() }
    dispatch({ type: 'REPLYING' })
    startWatchdog()
    return
  }
  void startListening()
}

export function closeVoiceConversation() {
  if (!active.value) return
  active.value = false
  abortMic()
  stopPlayback()
  stopWatchdog()
  cancelAnimationFrame(raf)
  document.removeEventListener('visibilitychange', onVisibility)
  // A question that never reached the chat goes back to the text box.
  if (unsent && machine.value.error === 'sendFailed') currentSender()?.restore(unsent)
  unsent = ''
  mark = null
  pendingAnswer.value = ''
  caption.value = ''
  level.value = 0
  machine.value = initialVoiceMachine
  void ctx?.suspend().catch(() => undefined)
}

// tapOrb: interrupt while speaking, listen again when waiting, send now
// while listening once speech was heard.
export function tapOrb() {
  if (!active.value) return
  unlockAudio()
  const state = machine.value.state
  if (state === 'speaking') {
    stopPlayback()
    dispatch({ type: 'INTERRUPT' })
    void startListening()
    return
  }
  if (state === 'listening') {
    if (mic?.vad.speaking) finishRecording()
    return
  }
  if (state === 'idle' || state === 'error') {
    if (machine.value.error === 'voiceUnavailable') return
    if (pendingAnswer.value) {
      machine.value = { state: 'speaking', error: null }
      void speakAnswer(pendingAnswer.value)
      return
    }
    muted.value = false
    void startListening()
  }
}

export function toggleMute() {
  if (!active.value) return
  unlockAudio()
  muted.value = !muted.value
  const state = machine.value.state
  if (muted.value) {
    if (state === 'listening') {
      abortMic()
      dispatch({ type: 'SUSPEND' })
    }
    return
  }
  if (state === 'idle') void startListening()
}

// resumeVoiceConversation continues after an approval was answered in the
// chat. Never called by voice: the person taps it.
export function resumeVoiceConversation() {
  if (!active.value || machine.value.state !== 'paused' || turn.value?.awaitingInput) return
  unlockAudio()
  if (!mark && turn.value?.replying) {
    mark = { assistantKeyBefore: '', sawReplying: true, sentAt: Date.now() }
  }
  if (mark) {
    dispatch({ type: 'RESUME' })
    startWatchdog()
    evaluate()
    return
  }
  machine.value = { state: 'idle', error: null }
  void startListening()
}

export function useVoiceConversation() {
  return {
    active,
    scope,
    machine,
    muted,
    level,
    caption,
    errorDetail,
    pendingAnswer,
    awaitingInput: computed(() => Boolean(turn.value?.awaitingInput)),
    open: openVoiceConversation,
    close: closeVoiceConversation,
    tapOrb,
    toggleMute,
    resume: resumeVoiceConversation,
  }
}

// ---------------------------------------------------------------------------
// Wiring with the chat

// useVoiceSender: the composer hands its send path to the voice mode, so a
// spoken question leaves exactly like a typed one. When no composer is left
// on the page, the mode closes and the microphone is released.
export function useVoiceSender(send: (text: string) => void, restore: (text: string) => void, target: VoiceScope = 'page') {
  const mine: Sender = { send, restore }
  senders[target] = mine
  if (orphanCheck && target === scope.value) {
    clearTimeout(orphanCheck)
    orphanCheck = null
  }
  onBeforeUnmount(() => {
    if (senders[target] !== mine) return
    senders[target] = null
    if (target !== scope.value) return
    orphanCheck = setTimeout(() => {
      orphanCheck = null
      if (!currentSender()) closeVoiceConversation()
    }, 2000)
  })
}

// useVoiceTurnSource: the conversation page tells the voice mode about its
// latest answer.
export function useVoiceTurnSource(source: () => VoiceTurn, target: VoiceScope = 'page') {
  const owner = Symbol('voice-turn')
  turnOwners[target] = owner
  watch(
    source,
    (value) => {
      if (turnOwners[target] !== owner) return
      turns[target].value = value
      if (target === scope.value) evaluate()
    },
    { immediate: true },
  )
  onBeforeUnmount(() => {
    if (turnOwners[target] !== owner) return
    turnOwners[target] = null
    turns[target].value = null
  })
}
