import { onMounted, reactive } from 'vue'
import { listKnowledgeBases } from '@/api/knowledge-base'
import { listWebSearchProviders } from '@/api/web-search-provider'
import { listSandboxConfigs } from '@/api/system'
import { useBrowserConnectionStore } from '@/stores/browserConnection'
import {
  UNKNOWN_READINESS,
  listPresence,
  type WorkspaceReadiness,
} from './workspaceReadiness'

type Part = keyof WorkspaceReadiness

/**
 * Lit, à l'ouverture de la page, ce que l'espace offre (voir workspaceReadiness.ts). Chaque lecture est
 * indépendante : une lecture refusée ou en échec laisse sa valeur à null (« on ne sait pas »).
 */
export function useWorkspaceReadiness(parts: Part[] = Object.keys(UNKNOWN_READINESS) as Part[]) {
  const readiness = reactive<WorkspaceReadiness>({ ...UNKNOWN_READINESS })
  const browser = useBrowserConnectionStore()

  const read = async (part: Part, loader: () => Promise<boolean | null>) => {
    if (!parts.includes(part)) return
    try {
      readiness[part] = await loader()
    } catch {
      readiness[part] = null
    }
  }

  const refresh = () => Promise.all([
    read('knowledge', async () => listPresence(await listKnowledgeBases())),
    read('webSearch', async () => listPresence(await listWebSearchProviders())),
    read('sandbox', async () => listPresence(await listSandboxConfigs())),
    read('browser', async () => {
      if (!browser.loaded) await browser.refresh()
      return browser.loaded ? browser.enabled : null
    }),
  ])

  onMounted(() => { void refresh() })

  return { readiness, refresh }
}
