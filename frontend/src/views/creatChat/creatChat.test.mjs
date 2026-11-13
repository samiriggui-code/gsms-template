import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = readFileSync(new URL('./creatChat.vue', import.meta.url), 'utf8')

test('new-session page sends the session as is, with no host project folder', () => {
  assert.match(source, /createSessions\(sessionData\)/)
  assert.match(source, /create-chat-composer/)
  assert.doesNotMatch(source, /withOptionalProjectDir|selectedProjectDir|hostSandboxEnabled|pickHostProjectDir/)
  assert.doesNotMatch(source, /createChat\.openProject/)
  assert.doesNotMatch(source, /approvalMode|GetApprovalMode|SetApprovalMode/)
  assert.doesNotMatch(source, /wailsjs\/go\/main\/App/)
})
