import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'

const panel = readFileSync(new URL('./SandboxSidePanel.vue', import.meta.url), 'utf8')

test('the side panel only carries the artifacts tab, with no terminal or desktop', () => {
  assert.match(panel, /id: 'artifacts'/)
  assert.doesNotMatch(panel, /id: 'terminal'|id: 'desktop'/)
  assert.doesNotMatch(panel, /SandboxTerminal|SandboxDesktop|ensureSandboxConfigs/)
  assert.match(panel, /<ChatArtifactsPanel/)
  assert.doesNotMatch(panel, /chat-sandbox-panel__title/)
  assert.doesNotMatch(panel, /<h3/)
})

test('panel slide-in is clipped to the viewport so it cannot create a document scrollbar', () => {
  assert.match(panel, /chat-sandbox-panel-clip/)
  assert.match(panel, /sandbox-panel-enter-from \.chat-sandbox-panel/)
  assert.match(panel, /translateX\(100%\)/)
  assert.match(panel, /:duration/)
})
