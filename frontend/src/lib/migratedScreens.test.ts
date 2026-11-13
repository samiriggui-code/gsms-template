/**
 * Garde-fou de la migration TDesign → shadcn-vue (docs/frontend-shadcn-vue.md) :
 * un fichier migré ne doit plus contenir de composant <t-…> ni d'import tdesign.
 * Ajouter chaque fichier migré à la liste.
 */
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const MIGRATED = [
  // Lot 2 : connexion et choix de l'espace
  'views/auth/Login.vue',
  'views/auth/WorkspaceOnboarding.vue',
  // Lot 3 : coque du back office
  'views/platform/index.vue',
  'components/menu.vue',
  'components/SessionSidebarRow.vue',
  'components/SessionSourceFilter.vue',
  'components/UserMenu.vue',
  'components/TenantSelector.vue',
  'components/GlobalInvitationBell.vue',
  'components/CreateTenantDialog.vue',
  'components/MyInvitationsDialog.vue',
  'components/GlobalCommandPalette.vue',
  'components/GlobalCommandPalette/ResultItem.vue',
  'components/upload-tasks/UploadTasksPanel.vue',
  'components/upload-tasks/UploadTaskRow.vue',
  'views/espace-ia/BriefReaderBar.vue',
  // Lot 4 : Pilotage
  'views/pilotage/PilotagePage.vue',
  'components/pilotage/CostDashboardPanel.vue',
  'components/pilotage/EvalSuitePanel.vue',
  'components/pilotage/FeedbackReviewPanel.vue',
  'components/gs/GsSearchSelect.vue',
]

for (const file of MIGRATED) {
  test(`${file} n'utilise plus TDesign`, () => {
    const source = readFileSync(new URL(`../${file}`, import.meta.url), 'utf8')
    assert.doesNotMatch(source, /<t-[a-z]/, 'composant <t-…> restant')
    assert.doesNotMatch(source, /from ['"]tdesign-/, 'import tdesign restant')
  })
}
