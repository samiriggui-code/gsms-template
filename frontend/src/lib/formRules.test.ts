import assert from 'node:assert/strict'
import test from 'node:test'
import { validateField, validateForm } from './formRules'

test('required, min, max, email and pattern rules return the first message', async () => {
  const rules = [
    { required: true, message: 'requis' },
    { email: true, message: 'email' },
  ]
  assert.equal(await validateField('', rules), 'requis')
  assert.equal(await validateField('abc', rules), 'email')
  assert.equal(await validateField('a@b.fr', rules), '')
  assert.equal(await validateField('abc', [{ min: 8, message: 'court' }]), 'court')
  assert.equal(await validateField('abcdefghi', [{ max: 4, message: 'long' }]), 'long')
  assert.equal(await validateField('abc', [{ pattern: /\d/, message: 'chiffre' }]), 'chiffre')
})

test('optional empty fields skip non-required rules, validators still run', async () => {
  assert.equal(await validateField('', [{ min: 3, message: 'court' }]), '')
  assert.equal(await validateField('x', [{ validator: (v: string) => v === 'y', message: 'diff' }]), 'diff')
})

test('validateForm collects one error per invalid field', async () => {
  const errors = await validateForm(
    { email: '', password: 'abcdefgh1' },
    { email: [{ required: true, message: 'requis' }], password: [{ min: 8, message: 'court' }] },
  )
  assert.deepEqual(errors, { email: 'requis' })
})
