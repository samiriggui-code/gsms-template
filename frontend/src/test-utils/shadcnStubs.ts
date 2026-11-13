/**
 * Remplaçants neutres des modules d'interface shadcn-vue pour les tests qui compilent seulement le script d'un
 * composant (vueFixture.component) : le rendu n'y est pas exécuté, seuls les imports doivent se résoudre.
 * Un test qui vérifie un appel (toast, confirmDialog…) passe son propre espion après `...shadcnStubs`.
 */
import { readdirSync } from 'node:fs'

// Valeur « n'importe quoi » : propriété, appel ou construction renvoient encore un remplaçant.
const any: any = new Proxy(function stub() {}, {
  get: (_target, key) => (key === '__esModule' ? false : key === Symbol.toPrimitive ? () => '' : any),
  apply: () => undefined,
  construct: () => ({}),
})

const uiDir = new URL('../components/ui/', import.meta.url)
const ui = Object.fromEntries(readdirSync(uiDir, { withFileTypes: true })
  .filter((d) => d.isDirectory())
  .map((d) => [`@/components/ui/${d.name}`, any]))

export const shadcnStubs: Record<string, unknown> = {
  ...ui,
  '@lucide/vue': any,
  'reka-ui': any,
  'vue-sonner': { toast: { success() {}, error() {}, warning() {}, info() {}, message() {} } },
  '@/lib/tagVariant': { tagVariant: () => 'secondary' },
  '@/lib/confirm': { confirmDialog: async () => true },
  '@/lib/utils': { cn: (...c: unknown[]) => c.filter(Boolean).join(' ') },
}
