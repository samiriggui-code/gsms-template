import assert from 'node:assert/strict'
import test from 'node:test'

import { conversationListFilters, keepSelected, periodBounds } from './conversationFilters'

const NOW = new Date('2026-11-08T12:00:00Z')

test('conversations : les vides ne sont jamais demandées, un filtre vide n’est pas envoyé', () => {
  assert.deepEqual(conversationListFilters({ query: '  ', assistant: '', period: 'all' }, NOW), {
    hasMessages: true,
    keyword: undefined,
    assistantId: undefined,
  })
})

test('conversations : recherche, assistant et période passent à l’API', () => {
  const f = conversationListFilters({ query: ' devis ', assistant: 'agent-1', period: 'month' }, NOW)
  assert.equal(f.keyword, 'devis')
  assert.equal(f.assistantId, 'agent-1')
  assert.equal(f.activeFrom, '2026-10-09T12:00:00.000Z')
  assert.equal(f.activeTo, undefined)
})

test('conversations : « plus de 30 jours » reprend ce qui est sorti de la barre', () => {
  assert.deepEqual(periodBounds('older', NOW), { activeTo: '2026-10-09T12:00:00.000Z' })
})

test('conversations : la journée commence à minuit, heure locale', () => {
  const from = new Date(periodBounds('today', NOW).activeFrom!)
  assert.equal(from.getHours(), 0)
  assert.equal(from.getDate(), NOW.getDate())
})

test('conversations : une ligne qui n’est plus affichée quitte la sélection', () => {
  assert.deepEqual(keepSelected(['a', 'b'], [{ id: 'b' }, { id: 'c' }]), ['b'])
})
