import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const less = readFileSync(new URL('./platform-viewport-mobile.less', import.meta.url), 'utf8')
const main = readFileSync(new URL('../../main.ts', import.meta.url), 'utf8')

test('platform viewport mobile stylesheet is wired into the app bundle', () => {
  assert.match(main, /platform-viewport-mobile\.less/)
  assert.match(less, /@media \(max-width: @platform-mobile-max\)/)
  assert.match(less, /@platform-mobile-max:\s*768px/)
  assert.match(less, /\.platform-route-outlet/)
  assert.match(less, /overflow-x:\s*auto/)
  assert.match(less, /\.settings-modal-shell,\s*\.platform-route-outlet\s*\{[\s\S]*?\.setting-row/)
  assert.match(less, /flex-direction:\s*column/)
})

test('settings controls fill the row at 390 px instead of keeping desktop widths', () => {
  assert.match(less, /flex:\s*1 1 auto !important/)
  assert.match(less, /max-width:\s*100% !important/)
  assert.match(less, /\.setting-control > \.t-select__wrap/)
  assert.match(less, /width:\s*100% !important/)
})
