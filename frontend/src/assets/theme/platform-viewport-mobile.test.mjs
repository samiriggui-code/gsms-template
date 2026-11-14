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
  assert.match(less, /\.setting-control > \[data-slot="select-trigger"\]/)
  assert.match(less, /width:\s*100% !important/)
})

test('list page headers put the description under the title, then the actions, on mobile', () => {
  assert.match(less, /\.header-title > \.title-row\s*\{\s*display:\s*contents;/)
  assert.match(less, /\.title-row > h2 \{ order: 1; \}/)
  assert.match(less, /> \.header-subtitle \{ order: 2; \}/)
  assert.match(less, /> \.header-actions \{\s*order: 4;/)
})

test('sidebar menu titles use the full sidebar width', () => {
  const menu = readFileSync(new URL('../../components/menu.vue', import.meta.url), 'utf8')
  const title = menu.match(/\.menu_title \{[\s\S]*?\}/)?.[0] ?? ''
  assert.doesNotMatch(title, /max-width:\s*120px/)
})
