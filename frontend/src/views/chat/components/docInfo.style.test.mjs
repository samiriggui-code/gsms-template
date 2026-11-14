import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

const here = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(join(here, 'docInfo.vue'), 'utf8')

test('les sources passent par les composants AI Elements, sans style maison', () => {
  assert.match(source, /from '@\/components\/ai-elements\/sources'/)
  assert.match(source, /<Sources[\s\S]*<SourcesTrigger[\s\S]*<SourcesContent/)
  assert.doesNotMatch(source, /<style/)
  assert.doesNotMatch(source, /--td-/)
})

test('doc header uses right/down chevron on the outer title only', () => {
  assert.match(source, /showReferBox \? ChevronDown : ChevronRight/)
  assert.doesNotMatch(source, /class="doc-group-arrow"/)
})
