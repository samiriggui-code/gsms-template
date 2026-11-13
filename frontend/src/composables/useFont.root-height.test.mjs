import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const font = readFileSync(new URL('./useFont.ts', import.meta.url), 'utf8')
const app = readFileSync(new URL('../App.vue', import.meta.url), 'utf8')

// Safari iOS en police « Petite » : la racine doit avoir une hauteur en px (innerHeight / zoom),
// pas 100 %, sinon l'appli s'arrête à 87 % de l'écran.
test('useFont publie --app-root-height = innerHeight / zoom et le recalcule au resize', () => {
  assert.match(font, /--app-root-height', `\$\{window\.innerHeight \/ scale\}px`/)
  assert.match(font, /addEventListener\('resize', syncRootHeight/)
})

test('html, body et #app utilisent --app-root-height', () => {
  assert.match(app, /height: var\(--app-root-height, 100%\);/)
})

test('sur mobile, le document ne défile pas dans l\'appli (en-tête toujours visible)', () => {
  assert.match(app, /@media \(max-width: 768px\)\s*\{\s*html:has\(\.platform-route-outlet\),\s*html:has\(\.platform-route-outlet\) body \{\s*overflow: hidden;/)
})
