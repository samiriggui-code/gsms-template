import assert from 'node:assert/strict'
import test from 'node:test'
import { barRatios, budgetPercent, cleanPrices, money, type UsageBucket } from './costDashboard'

const day = (cost: number, tokens: number): UsageBucket => ({
  key: 'd', label: 'd', answers: 1, prompt_tokens: 0, completion_tokens: 0, total_tokens: tokens, cost, priced: true,
})

test('cleanPrices drops empty, negative and blank entries', () => {
  assert.deepEqual(cleanPrices({ a: { input_per_million: 2 }, b: {}, c: { input_per_million: -1 }, ' ': { output_per_million: 1 } }),
    { a: { input_per_million: 2, output_per_million: 0 } })
})

test('barRatios scales on cost or tokens', () => {
  const days = [day(1, 100), day(2, 50), day(0, 0)]
  assert.deepEqual(barRatios(days, true), [0.5, 1, 0])
  assert.deepEqual(barRatios(days, false), [1, 0.5, 0])
  assert.deepEqual(barRatios([], true), [])
})

test('money keeps small amounts readable', () => {
  assert.match(money(0.0123, 'EUR'), /0,0123/)
  assert.match(money(12.5, 'EUR'), /12,50/)
  assert.match(money(0.4971, 'EUR'), /0,50/)
})

test('budgetPercent caps at 100 and is null without a budget', () => {
  assert.equal(budgetPercent(5, 0), null)
  assert.equal(budgetPercent(5, undefined), null)
  assert.equal(budgetPercent(2.5, 10), 25)
  assert.equal(budgetPercent(30, 10), 100)
  assert.equal(budgetPercent(undefined, 10), 0)
})
