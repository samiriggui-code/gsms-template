import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const shell = readFileSync(new URL('./SettingsModalShell.vue', import.meta.url), 'utf8')
const resourceCard = readFileSync(new URL('./css/resource-card.less', import.meta.url), 'utf8')
const costPanel = readFileSync(new URL('./pilotage/CostDashboardPanel.vue', import.meta.url), 'utf8')
const pilotage = readFileSync(new URL('../views/pilotage/PilotagePage.vue', import.meta.url), 'utf8')

test('settings shell reads props only after defineProps (no ReferenceError on mount)', () => {
  const script = shell.slice(shell.indexOf('<script setup'))
  assert.ok(script.indexOf('const props = withDefaults') < script.indexOf('() => props.visible'))
})

test('settings shell shows a sticky top bar on mobile with room for the close button', () => {
  assert.match(shell, /\.settings-mobile-sections-toggle \{[\s\S]*?position: sticky;[\s\S]*?padding: 0 56px 0 16px;/)
  assert.match(shell, /\.close-btn \{\s*top: max\(4px, env\(safe-area-inset-top\)\);/)
})

test('list page header actions wrap on narrow screens instead of being clipped', () => {
  assert.match(resourceCard, /@media \(max-width: 720px\) \{\s*\.header-actions \{\s*flex-wrap: wrap;/)
})

test('pilotage page tightens its padding on mobile and the cost panel tolerates null lists', () => {
  assert.match(pilotage, /@media \(max-width: 720px\)[\s\S]*?padding: 16px 16px 24px;/)
  assert.match(costPanel, /dash\.unpriced_models\?\.length/)
})
