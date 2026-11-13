import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = readFileSync(new URL('./ChatHeader.vue', import.meta.url), 'utf8')

test('the header no longer shows a host sandbox workspace', () => {
  assert.doesNotMatch(source, /hostWorkspaceHeaderText|workspaceLabel|host_workspace_dir/)
})
