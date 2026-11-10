import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DEFAULT_VAD,
  SEND_TIMEOUT_MS,
  createVad,
  decideAnswer,
  initialVoiceMachine,
  micErrorFrom,
  orbLevel,
  rmsLevel,
  speechText,
  splitSpeech,
  transition,
  vadStep,
  voiceErrorFrom,
  voiceTurnFromMessages,
  type VadEvent,
  type VoiceEvent,
  type VoiceMachine,
  type VoiceTurn,
} from './voiceConversation.ts'

// Feeds a level every 50 ms from `from` to `to` and returns the events seen.
function feed(level: number, from: number, to: number, state = createVad(0)) {
  let vad = state
  const events: Array<{ at: number; event: VadEvent }> = []
  for (let now = from; now <= to; now += 50) {
    const out = vadStep(vad, level, now)
    vad = out.vad
    if (out.event !== 'none') events.push({ at: now, event: out.event })
  }
  return { vad, events }
}

test('the VAD ends the question about 1.2 s after speech stops', () => {
  const calibrated = feed(0.002, 0, 300).vad
  const spoken = feed(0.08, 350, 2000, calibrated)
  assert.deepEqual(spoken.events.map((e) => e.event), ['speechStart'])
  const silent = feed(0.002, 2050, 4000, spoken.vad)
  assert.equal(silent.events[0]?.event, 'speechEnd')
  // Last loud frame at 2000 ms: the end comes 1200 ms later, not before.
  assert.equal(silent.events[0]?.at, 3200)
})

test('a short pause inside a sentence does not end it', () => {
  const calibrated = feed(0.002, 0, 300).vad
  let { vad } = feed(0.08, 350, 1500, calibrated)
  const pause = feed(0.002, 1550, 2500, vad)
  assert.deepEqual(pause.events, [])
  vad = feed(0.08, 2550, 3000, pause.vad).vad
  const end = feed(0.002, 3050, 5000, vad)
  assert.equal(end.events[0]?.event, 'speechEnd')
  assert.equal(end.events[0]?.at, 4200)
})

test('a click is not speech and silence gives up after the timeout', () => {
  const calibrated = feed(0.002, 0, 300).vad
  // 100 ms of noise: shorter than minSpeechMs.
  const click = feed(0.2, 350, 400, calibrated)
  assert.deepEqual(click.events, [])
  const quiet = feed(0.002, 450, DEFAULT_VAD.noSpeechMs + 100, click.vad)
  assert.deepEqual(quiet.events[0], { at: DEFAULT_VAD.noSpeechMs, event: 'noSpeech' })
})

test('speech louder than the room is needed in a noisy room', () => {
  // Room noise at 0.03: 0.05 is under 2.5 x noise, so nothing starts.
  const calibrated = feed(0.03, 0, 300).vad
  assert.deepEqual(feed(0.05, 350, 2000, calibrated).events, [])
  assert.deepEqual(feed(0.12, 350, 1000, calibrated).events.map((e) => e.event), ['speechStart'])
})

test('one question stops at 60 s', () => {
  const calibrated = feed(0.002, 0, 300).vad
  const long = feed(0.08, 350, DEFAULT_VAD.maxMs + 50, calibrated)
  const stop = long.events.find((e) => e.event === 'maxDuration')
  assert.equal(stop?.at, DEFAULT_VAD.maxMs)
  assert.deepEqual(long.events.map((e) => e.event)[0], 'speechStart')
})

test('levels: RMS of a frame and the orb scale', () => {
  assert.equal(rmsLevel([]), 0)
  assert.equal(rmsLevel([0.5, -0.5, 0.5, -0.5]), 0.5)
  assert.equal(orbLevel(0), 0)
  assert.equal(orbLevel(1), 1)
  assert.ok(orbLevel(0.05) > orbLevel(0.01))
  assert.ok(orbLevel(0.05) > 0 && orbLevel(0.05) < 1)
})

function run(events: VoiceEvent[], start: VoiceMachine = initialVoiceMachine): VoiceMachine {
  let machine = start
  for (const event of events) machine = transition(machine, event) ?? machine
  return machine
}

test('one spoken exchange goes listen → transcribe → think → speak → listen', () => {
  let m = transition(initialVoiceMachine, { type: 'LISTEN' })!
  assert.equal(m.state, 'listening')
  m = transition(m, { type: 'SPEECH_END' })!
  assert.equal(m.state, 'transcribing')
  m = transition(m, { type: 'TRANSCRIBED', text: 'Bonjour' })!
  assert.equal(m.state, 'thinking')
  m = transition(m, { type: 'ANSWER_READY' })!
  assert.equal(m.state, 'speaking')
  m = transition(m, { type: 'SPOKEN' })!
  assert.equal(m.state, 'listening')
})

test('an empty transcript listens again, nothing heard waits for a tap', () => {
  assert.equal(run([{ type: 'LISTEN' }, { type: 'SPEECH_END' }, { type: 'TRANSCRIBED', text: '  ' }]).state, 'listening')
  assert.equal(run([{ type: 'LISTEN' }, { type: 'NO_SPEECH' }]).state, 'idle')
})

test('tapping the orb while speaking interrupts and listens', () => {
  const speaking: VoiceMachine = { state: 'speaking', error: null }
  assert.equal(transition(speaking, { type: 'INTERRUPT' })?.state, 'listening')
  // An interrupt means nothing in another state.
  assert.equal(transition({ state: 'thinking', error: null }, { type: 'INTERRUPT' }), null)
})

test('an approval pauses the loop and only an explicit resume continues it', () => {
  for (const state of ['listening', 'transcribing', 'thinking', 'speaking', 'idle'] as const) {
    assert.equal(transition({ state, error: null }, { type: 'AWAITING_INPUT' })?.state, 'paused')
  }
  const paused: VoiceMachine = { state: 'paused', error: null }
  assert.equal(transition(paused, { type: 'ANSWER_READY' }), null)
  assert.equal(transition(paused, { type: 'LISTEN' }), null)
  assert.equal(transition(paused, { type: 'RESUME' })?.state, 'thinking')
})

test('errors keep their code and a new tap clears them', () => {
  const failed = run([{ type: 'LISTEN' }, { type: 'FAIL', code: 'micDenied' }])
  assert.deepEqual(failed, { state: 'error', error: 'micDenied' })
  assert.deepEqual(transition(failed, { type: 'LISTEN' }), { state: 'listening', error: null })
})

test('hiding the tab or muting stops listening and speaking, not thinking', () => {
  assert.equal(transition({ state: 'listening', error: null }, { type: 'SUSPEND' })?.state, 'idle')
  assert.equal(transition({ state: 'speaking', error: null }, { type: 'SUSPEND' })?.state, 'idle')
  assert.equal(transition({ state: 'thinking', error: null }, { type: 'SUSPEND' }), null)
})

test('late events are dropped', () => {
  assert.equal(transition({ state: 'idle', error: null }, { type: 'SPEECH_END' }), null)
  assert.equal(transition({ state: 'listening', error: null }, { type: 'TRANSCRIBED', text: 'x' }), null)
  assert.equal(transition({ state: 'listening', error: null }, { type: 'SPOKEN' }), null)
})

test('speechText drops code, links, citations and formatting', () => {
  const md = [
    '<think>private reasoning</think>',
    '## Résultat',
    '',
    'Voici **le point clé** et _un détail_ [1][^2].',
    '- Lire [la procédure](https://example.org/a_(b)) <kb doc="x" chunk_id="1" />',
    '1. Appeler `ouvrir()` ensuite',
    '',
    '```go',
    'func main() {}',
    '```',
    '![schéma](img.png) Voir https://example.org/page.',
    '',
    '| Indicateur | Statut |',
    '|---|---|',
    '| 1 | à revoir |',
    '---',
  ].join('\n')
  const out = speechText(md)
  assert.equal(
    out,
    'Résultat\n\nVoici le point clé et un détail.\nLire la procédure\nAppeler ouvrir() ensuite\n\nVoir.\n\nIndicateur, Statut.\n\n1, à revoir.',
  )
  assert.doesNotMatch(out, /func main|https?:|\*|#|\[|<kb|private reasoning/)
})

test('speechText unwraps final-answer wrappers and keeps plain text', () => {
  assert.equal(speechText('<final_answer>Oui, c\'est prêt.</final_answer>'), 'Oui, c\'est prêt.')
  assert.equal(speechText('Bonjour.'), 'Bonjour.')
  assert.equal(speechText(''), '')
})

test('splitSpeech starts short and ends pieces on sentences', () => {
  const sentence = 'Une phrase de longueur moyenne qui se termine ici.'
  const text = Array.from({ length: 12 }, () => sentence).join(' ')
  const pieces = splitSpeech(text, 120, 300)
  assert.ok(pieces[0].length <= 120)
  assert.ok(pieces.slice(1).every((p) => p.length <= 300))
  assert.ok(pieces.every((p) => p.endsWith('.')))
  assert.equal(pieces.join(' '), text)
  assert.deepEqual(splitSpeech('   '), [])
})

test('splitSpeech cuts an endless sentence at word boundaries', () => {
  const words = Array.from({ length: 200 }, (_, i) => `mot${i}`).join(' ')
  const pieces = splitSpeech(words, 100, 200)
  assert.ok(pieces.every((p) => p.length <= 200))
  assert.equal(pieces.join(' '), words)
})

const turn = (over: Partial<VoiceTurn> = {}): VoiceTurn => ({
  assistantKey: 'a2',
  replying: false,
  completed: true,
  awaitingInput: false,
  text: 'Réponse.',
  ...over,
})

test('the answer is spoken once the new turn is complete', () => {
  const mark = { assistantKeyBefore: 'a1', sawReplying: false, sentAt: 0 }
  assert.equal(decideAnswer(turn(), mark, 1000), 'speak')
  assert.equal(decideAnswer(turn({ replying: true, completed: false }), mark, 1000), 'wait')
  // The previous answer is not read again while the new one has not started.
  assert.equal(decideAnswer(turn({ assistantKey: 'a1' }), mark, 1000), 'wait')
  assert.equal(decideAnswer(turn({ assistantKey: 'a1' }), { ...mark, sawReplying: true }, 1000), 'speak')
  assert.equal(decideAnswer(turn({ text: '```\ncode\n```' }), mark, 1000), 'empty')
})

test('an approval card pauses, and a message that never left is reported', () => {
  const mark = { assistantKeyBefore: 'a1', sawReplying: true, sentAt: 0 }
  assert.equal(decideAnswer(turn({ awaitingInput: true, replying: true }), mark, 1000), 'pause')
  const notSent = { assistantKeyBefore: 'a1', sawReplying: false, sentAt: 0 }
  assert.equal(decideAnswer(turn({ assistantKey: 'a1' }), notSent, SEND_TIMEOUT_MS + 1), 'lost')
  assert.equal(decideAnswer(null, notSent, 1000), 'wait')
  assert.equal(decideAnswer(null, notSent, SEND_TIMEOUT_MS + 1), 'lost')
})

test('voiceTurnFromMessages reads the latest assistant message and open prompts', () => {
  const messages = [
    { role: 'user', content: 'Q1' },
    { role: 'assistant', id: 'm1', request_id: 'r1', content: 'A1', is_completed: true },
    { role: 'user', content: 'Q2' },
    {
      role: 'assistant',
      id: 'm2',
      request_id: 'r2',
      content: '',
      is_completed: false,
      agentEventStream: [{ type: 'tool_approval_required', resolved: false }],
    },
  ]
  assert.deepEqual(voiceTurnFromMessages(messages, true), {
    assistantKey: 'r2',
    replying: true,
    completed: false,
    awaitingInput: true,
    text: '',
  })
  messages[3].agentEventStream = [{ type: 'tool_approval_required', resolved: true }]
  assert.equal(voiceTurnFromMessages(messages, true).awaitingInput, false)
  assert.equal(voiceTurnFromMessages(messages, true, 1).awaitingInput, true)
  assert.equal(voiceTurnFromMessages([{ role: 'assistant', run_state: 'awaiting_input' }], false).awaitingInput, true)
  assert.equal(voiceTurnFromMessages([], false).assistantKey, '')
})

test('API and microphone failures map to clear messages', () => {
  assert.equal(voiceErrorFrom({ message: 'Network Error' }, true, 'speakFailed'), 'offline')
  assert.equal(voiceErrorFrom({ status: 500 }, false, 'speakFailed'), 'offline')
  assert.equal(voiceErrorFrom({ status: 403, message: 'désactivée' }, true, 'speakFailed'), 'voiceUnavailable')
  assert.equal(
    voiceErrorFrom({ status: 400, message: 'Aucun modèle de synthèse vocale' }, true, 'speakFailed'),
    'voiceUnavailable',
  )
  assert.equal(voiceErrorFrom({ status: 503, message: 'fournisseur' }, true, 'transcribeFailed'), 'transcribeFailed')
  assert.equal(micErrorFrom({ name: 'NotAllowedError' }), 'micDenied')
  assert.equal(micErrorFrom({ name: 'NotFoundError' }), 'micUnsupported')
})
