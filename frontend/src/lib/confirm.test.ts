import assert from 'node:assert/strict'
import test from 'node:test'
import { acceptConfirm, confirmDialog, confirmState, settleConfirm } from './confirm'

test('confirmDialog resolves true after accept and runs onConfirm', async () => {
  let ran = 0
  const p = confirmDialog({ title: 'Supprimer ?', onConfirm: () => { ran++ } })
  assert.equal(confirmState.open, true)
  await acceptConfirm()
  assert.equal(await p, true)
  assert.equal(ran, 1)
  assert.equal(confirmState.open, false)
})

test('confirmDialog resolves false on cancel', async () => {
  const p = confirmDialog({ title: 'Supprimer ?' })
  settleConfirm(false)
  assert.equal(await p, false)
})

test('a new confirm settles the previous one as false', async () => {
  const first = confirmDialog({ title: 'A' })
  const second = confirmDialog({ title: 'B' })
  assert.equal(await first, false)
  settleConfirm(true)
  assert.equal(await second, true)
})
