import assert from 'node:assert/strict'
import test from 'node:test'
import { createI18n } from 'vue-i18n'
import enUS from './locales/en-US'
import frFR from './locales/fr-FR'
import { frenchPluralRule, pluralRules } from './pluralizationRules'

function i18nFor(locale: 'fr-FR' | 'en-US') {
  return createI18n({ legacy: false, locale, pluralRules, messages: { 'fr-FR': frFR, 'en-US': enUS } }).global
}

test('French rule: 0 and 1 are singular, 2 and more plural', () => {
  assert.equal(frenchPluralRule(0, 2), 0)
  assert.equal(frenchPluralRule(1, 2), 0)
  assert.equal(frenchPluralRule(2, 2), 1)
  assert.equal(frenchPluralRule(17, 2), 1)
  // Three forms keep « zéro | un | plusieurs ».
  assert.equal(frenchPluralRule(0, 3), 0)
  assert.equal(frenchPluralRule(1, 3), 1)
  assert.equal(frenchPluralRule(5, 3), 2)
  assert.equal(pluralRules['fr-FR'], frenchPluralRule)
  assert.equal(pluralRules['en-US'], undefined, 'en-US keeps the vue-i18n default rule')
})

test('French counters pick the right form from the count parameter', () => {
  const { t } = i18nFor('fr-FR')
  assert.equal(t('knowledgeBase.documentCount', { count: 0 }), '0 document')
  assert.equal(t('knowledgeBase.documentCount', { count: 1 }), '1 document')
  assert.equal(t('knowledgeBase.documentCount', { count: 2 }), '2 documents')
  assert.equal(t('knowledgeBase.folderTree.totalDocuments', { count: 1 }), '1 document au total')
  assert.equal(t('knowledgeBase.folderTree.filteredCount', { count: 1 }), '1 document correspondant')
  assert.equal(t('mentionDetail.faqCount', { count: 1 }), '1 question-réponse')
  assert.equal(t('organization.cardStats.members', { count: 1 }), '1 membre')
  assert.equal(t('organization.cardStats.members', { count: 3 }), '3 membres')
  assert.equal(t('knowledgeBase.selectedCount', { count: 1 }), '1 sélectionné')
  assert.equal(t('knowledgeBase.folderTree.countHint', { direct: 1, total: 4, count: 1 }),
    '1 document dans ce dossier ; 4 en comptant les sous-dossiers')
})

test('English counters keep « 0 documents » and « 1 document »', () => {
  const { t } = i18nFor('en-US')
  assert.equal(t('knowledgeBase.documentCount', { count: 0 }), '0 documents')
  assert.equal(t('knowledgeBase.documentCount', { count: 1 }), '1 document')
  assert.equal(t('knowledgeBase.documentCount', { count: 2 }), '2 documents')
  assert.equal(t('mcpSettings.toolCount', { count: 1 }), '1 tool')
  assert.equal(t('organization.cardStats.knowledgeBases', { count: 1 }), '1 knowledge base')
})

test('folder contents render each noun with its own number', () => {
  for (const [locale, expected] of [
    ['fr-FR', ['1 document / 0 dossier', '1 document / 1 dossier', '2 documents / 3 dossiers']],
    ['en-US', ['1 document / 0 folders', '1 document / 1 folder', '2 documents / 3 folders']],
  ] as const) {
    const { t } = i18nFor(locale)
    const render = (documents: number, folders: number) => t('knowledgeBase.folderTree.folderContentsCount', {
      documentsLabel: t('knowledgeBase.documentCount', { count: documents }), folders, count: folders,
    })
    assert.deepEqual([render(1, 0), render(1, 1), render(2, 3)], expected)
  }
})
