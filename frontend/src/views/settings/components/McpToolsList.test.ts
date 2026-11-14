import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

const here = dirname(fileURLToPath(import.meta.url))
const list = readFileSync(join(here, 'McpToolsList.vue'), 'utf8')
const panel = readFileSync(join(here, 'McpMetadataPanel.vue'), 'utf8')

test('tool details open in a popup with description, parameters and schema tabs', () => {
  assert.match(list, /<Popover\b/)
  assert.match(list, /mcp-tool-detail-popup/)
  assert.match(list, /mcpMetadata.details/)
  assert.match(list, /mcpMetadata.description/)
  // Onglets shadcn-vue (Tabs) pilotés par schemaView : description, paramètres, schéma complet.
  assert.match(list, /<Tabs :model-value="schemaView"/)
  assert.match(list, /<TabsTrigger[\s\S]*?v-for="tab in detailTabs"[\s\S]*?:value="tab"/)
  assert.match(list, /detailTabs = \['description', 'parameters', 'schema'\]/)
  assert.match(list, /mcpMetadata.parameters/)
  assert.match(list, /mcpMetadata.fullSchema/)
  assert.match(list, /mcpSchemaParameters/)
  assert.doesNotMatch(list, /<Dialog\b|t-dialog/)
  assert.doesNotMatch(list, /hideParameters/)
})

test('server documentation sits on the snapshot row as a popup', () => {
  assert.match(panel, /mcp-server-docs-popup-overlay/)
  // Le déclencheur de la documentation (Popover shadcn-vue) est dans la ligne snapshot-meta.
  const snapshotRow = panel.match(/<p v-if="snapshot" class="snapshot-meta">([\s\S]*?)<\/p>/)?.[1] ?? ''
  assert.match(snapshotRow, /<Popover v-else v-model:open="docsOpen">/)
  assert.match(snapshotRow, /<PopoverTrigger as-child><Button[\s\S]*?:aria-expanded="docsOpen"[\s\S]*?:aria-label="t\('mcpMetadata.serverDocumentation'\)"/)
  assert.doesNotMatch(panel, /<details/)
  assert.match(panel, /metadata-body/)
})
