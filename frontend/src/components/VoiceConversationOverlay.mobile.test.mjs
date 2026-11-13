import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const overlay = readFileSync(new URL('./VoiceConversationOverlay.vue', import.meta.url), 'utf8')
const button = readFileSync(new URL('./VoiceConversationButton.vue', import.meta.url), 'utf8')
const inputField = readFileSync(new URL('./Input-field.vue', import.meta.url), 'utf8')
const controller = readFileSync(new URL('../composables/useVoiceConversation.ts', import.meta.url), 'utf8')
const styles = overlay.slice(overlay.indexOf('<style'))

test('the voice screen fills a phone and keeps clear of the notch and the home bar', () => {
  assert.match(styles, /\.voice-overlay\s*\{[\s\S]*?position:\s*fixed;[\s\S]*?inset:\s*0;/)
  // 100dvh divisé par le zoom de la taille de police (useFont), sinon « Petite » raccourcit l'écran.
  assert.match(styles, /min-height:\s*calc\(100dvh \/ var\(--app-zoom, 1\)\);/)
  for (const side of ['top', 'right', 'bottom', 'left']) {
    assert.match(styles, new RegExp(`env\\(safe-area-inset-${side}\\)`), side)
  }
  // The orb never overflows a 390 px screen.
  assert.match(styles, /\.voice-orb\s*\{[\s\S]*?width:\s*min\(56vw,\s*240px\);/)
  assert.match(styles, /@media \(max-width: 480px\)/)
})

test('touch targets are at least 44 px', () => {
  assert.match(styles, /\.voice-round\s*\{[\s\S]*?width:\s*56px;[\s\S]*?height:\s*56px;/)
  assert.match(styles, /\.voice-round--ghost\s*\{[\s\S]*?width:\s*44px;[\s\S]*?height:\s*44px;/)
})

test('colours come from the theme tokens only', () => {
  assert.doesNotMatch(styles, /#[0-9a-fA-F]{3,8}\b/)
  assert.doesNotMatch(styles, /\brgba?\(/)
  assert.match(styles, /z-index:\s*var\(--z-drawer\)/)
})

test('the paused pill fits a phone and never answers an approval', () => {
  assert.match(styles, /\.voice-pill\s*\{[\s\S]*?width:\s*min\(460px,\s*calc\(100vw - 32px\)\);/)
  assert.match(overlay, /:disabled="awaitingInput"/)
  assert.doesNotMatch(overlay + controller, /approve|respondToolApproval|resolvePrompt/i)
})

test('Escape closes the voice screen and every error offers the way back to text', () => {
  assert.match(overlay, /event\.key === 'Escape'/)
  assert.match(overlay, /voice\.conversation\.backToText/)
})

test('the wave button sits next to Send and only shows when voice can work', () => {
  const right = inputField.slice(inputField.indexOf('<div class="control-right">'))
  assert.ok(right.indexOf('<VoiceConversationButton') < right.indexOf('send-btn'))
  assert.match(button, /status\.value\?\.dictation && status\.value\?\.read_aloud/)
  assert.match(button, /voiceConversationSupported\(\)/)
})

test('the microphone is released and playback stopped when the mode closes', () => {
  const close = controller.slice(controller.indexOf('export function closeVoiceConversation'))
  assert.match(close.slice(0, 800), /abortMic\(\)/)
  assert.match(close.slice(0, 800), /stopPlayback\(\)/)
  assert.match(controller, /visibilitychange/)
})
