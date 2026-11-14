import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const inputField = readFileSync(new URL('./Input-field.vue', import.meta.url), 'utf8')
const chatPage = readFileSync(new URL('../views/chat/index.vue', import.meta.url), 'utf8')

test('composer browser button is disabled and opens settings when the extension is offline', () => {
  const button = inputField.slice(
    inputField.indexOf('class="control-btn browser-source-btn"'),
    inputField.indexOf('<BrowserIcon class="control-icon" />'),
  )
  assert.match(button, /disabled: browserConnection\.knownOffline/)
  assert.match(button, /active: settingsStore\.isLocalBrowserEnabled && browserConnection\.online/)
  assert.match(button, /:aria-disabled="browserConnection\.knownOffline"/)
  assert.match(inputField, /if \(browserConnection\.knownOffline\) \{\s*openBrowserConnectionSettings\(\)/)
  assert.match(inputField, /router\.push\(toolboxLocation\('browserconnection'\)\)/)
  assert.match(inputField, /browserConnection\.watchStatus\(\)/)
  assert.match(inputField, /\$t\('localBrowser\.reconnectHint'\)|\$t\(browserSourceUnavailableHint\)/)
})

test('mention button is a shadcn icon button like the other controls, the count stays on the chips', () => {
  const button = inputField.slice(inputField.indexOf("setAnchor('at', c)"), inputField.indexOf('<AtSign'))
  assert.match(button, /variant="ghost" size="icon-sm" class="control-btn kb-btn"/)
  assert.match(button, /'active': allSelectedItems\.length > 0/)
  assert.match(button, /'disabled': isMentionDisabled/)
  assert.doesNotMatch(inputField, /class="kb-count"/)
})

test('a selected control keeps the primary color on hover, from theme tokens only', () => {
  const css = inputField.slice(inputField.indexOf('<style scoped>'))
  assert.match(css, /\.control-btn\.active,\s*\.control-btn\.active:hover \{[\s\S]*?color: var\(--primary\)/)
  assert.doesNotMatch(css, /--td-/)
  assert.doesNotMatch(css, /#[0-9a-fA-F]{3,8}\b/)
})

test('a chat turn does not request the local browser while the extension is known offline', () => {
  assert.match(
    chatPage,
    /local_browser_enabled:\s*!props\.embeddedMode && agentEnabled && useSettingsStoreInstance\.isLocalBrowserEnabled && !useBrowserConnectionStore\(\)\.knownOffline/,
  )
})
