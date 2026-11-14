import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'

const manager = readFileSync(new URL('./FAQEntryManager.vue', import.meta.url), 'utf8')
const batchBar = readFileSync(new URL('./FAQBatchBar.vue', import.meta.url), 'utf8')
const locales = [
  readFileSync(new URL('../../../i18n/locales/fr-FR.ts', import.meta.url), 'utf8'),
  readFileSync(new URL('../../../i18n/locales/en-US.ts', import.meta.url), 'utf8'),
]

test('les actions groupées FAQ passent par les événements du composant, sans événement global', () => {
  assert.match(manager, /import FAQBatchBar from '\.\/FAQBatchBar\.vue'/)
  assert.match(manager, /<FAQBatchBar[\s\S]*?@batch-tag="openBatchTagDialog"/)
  assert.match(manager, /@enable="handleBatchStatusChange\(true\)"/)
  assert.match(manager, /@disable="handleBatchStatusChange\(false\)"/)
  assert.match(manager, /@delete="handleBatchDelete"/)
  assert.doesNotMatch(manager, /faqMenuAction/)
  assert.doesNotMatch(manager, /faqSelectionChanged/)
})

test('la barre d’actions groupées affiche les actions valides selon la sélection et les droits', () => {
  assert.match(batchBar, /v-if="count > 0 && \(canEdit \|\| canManage\)"/)
  assert.match(batchBar, /v-if="canEdit && disabledCount > 0"/)
  assert.match(batchBar, /v-if="canEdit && enabledCount > 0"/)
  // Lot 5 (shadcn-vue) : la suppression en lot, réservée à canManage, passe par confirmDialog.
  assert.match(batchBar, /<Button v-if="canManage"[^>]*@click\.stop="askDelete"/)
  assert.match(batchBar, /confirmDialog\(/)
  assert.match(manager, /const canSelectEntries = computed\(\(\) => canEdit\.value \|\| canManage\.value\)/)
  assert.match(manager, /if \(!canSelectEntries\.value \|\| batchActionLoading\.value\) return/)
})

test('les actions dangereuses demandent confirmation et aucune requête groupée n’est envoyée deux fois', () => {
  assert.match(batchBar, /confirmBatchDelete/)
  assert.match(batchBar, /onConfirm: \(\) => emit\('delete'\)/)
  assert.match(batchBar, /const actionLoading = computed/)
  assert.match(manager, /const batchDeleteLoading = ref\(false\)/)
  assert.match(manager, /const batchTagLoading = ref\(false\)/)
  assert.match(manager, /const batchStatusAction = ref<'enable' \| 'disable' \| null>\(null\)/)
  assert.match(manager, /finally \{\s*batchDeleteLoading\.value = false\s*\}/)
  assert.match(manager, /finally \{\s*batchTagLoading\.value = false\s*\}/)
  assert.match(manager, /finally \{\s*batchStatusAction\.value = null\s*\}/)
})

test('chaque langue proposée contient les textes des actions groupées FAQ', () => {
  for (const locale of locales) {
    assert.match(locale, /batchEnable:/)
    assert.match(locale, /batchDisable:/)
    assert.match(locale, /batchDelete:/)
    assert.match(locale, /confirmBatchDelete:/)
    assert.match(locale, /batchDeleteSuccess:/)
  }
})
