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
  assert.match(shell, /.settings-mobile-sections-toggle \{[\s\S]*?position: relative;[\s\S]*?padding: 0 56px 0 16px;/)
  assert.match(shell, /\.close-btn \{\s*top: max\(4px, env\(safe-area-inset-top\)\);/)
})

test('list page header actions wrap on narrow screens instead of being clipped', () => {
  assert.match(resourceCard, /@media \(max-width: 720px\) \{\s*\.header-actions \{\s*flex-wrap: wrap;/)
})

test('pilotage page tightens its padding on mobile and the cost panel tolerates null lists', () => {
  // Lot 4 (shadcn-vue) : marges mobiles 16 px / 16 px / 24 px en classes Tailwind, plus larges à partir de md.
  assert.match(pilotage, /class="gs-ui[^"]*\bpx-4 pt-4 pb-6 md:px-8\b/)
  assert.match(costPanel, /dash\.unpriced_models\?\.length/)
})

const automationTemplates = readFileSync(new URL('../views/espace-ia/AutomationTemplates.vue', import.meta.url), 'utf8')
const espaceIaFr = readFileSync(new URL('../views/espace-ia/i18n/fr-FR.ts', import.meta.url), 'utf8')
const artifactLibrary = readFileSync(new URL('../views/artifacts/ArtifactLibrary.vue', import.meta.url), 'utf8')

test('list pages scroll as a whole on mobile instead of freezing the header', () => {
  assert.match(resourceCard, /\.resource-list-content\(\) \{[\s\S]*?@media \(max-width: 720px\) \{[\s\S]*?overflow-y: auto;/)
  assert.match(resourceCard, /\.resource-list-main\(\) \{[\s\S]*?@media \(max-width: 720px\) \{[\s\S]*?overflow: visible;/)
  // Infinite scroll of Productions must observe the viewport once .library-main stops scrolling.
  assert.match(artifactLibrary, /matchMedia\?\.\('\(max-width: 720px\)'\)\?\.matches \? null : scrollRoot\.value/)
})

test('an unavailable automation template names what is missing and links to it', () => {
  assert.match(automationTemplates, /espaceIa\.automations\.missingNeeds/)
  assert.match(automationTemplates, /@click="openSetup\(need\)"/)
  assert.match(espaceIaFr, /knowledge: 'au moins une base de connaissances'/)
})

const useFont = readFileSync(new URL('../composables/useFont.ts', import.meta.url), 'utf8')
const settingsView = readFileSync(new URL('../views/settings/Settings.vue', import.meta.url), 'utf8')

test('font size zoom does not shrink full-height panels (Petite cut the settings at 87 %)', () => {
  assert.match(useFont, /setProperty\('--app-zoom', scale\)/)
  assert.match(shell, /align-self: stretch;/)
  assert.match(shell, /max-height: calc\(100vh \/ var\(--app-zoom, 1\) - 40px\)/)
  assert.doesNotMatch(settingsView, /settings-modal-shell--platform-mobile > \.settings-modal \{[^}]*height: 100dvh/)
})
