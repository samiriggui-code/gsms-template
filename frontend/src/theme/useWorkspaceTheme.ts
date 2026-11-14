/**
 * Thème de couleurs de l'espace : chargé après la connexion (et à chaque changement
 * d'espace), appliqué à toute l'interface, gardé en mémoire locale pour s'afficher
 * dès le chargement suivant, avant la réponse du serveur.
 */
import { ref, watch } from 'vue'
import { getWorkspaceTheme } from '@/api/uiTheme'
import { useAuthStore } from '@/stores/auth'
import { applyWorkspaceTheme } from './applyColorTheme'
import type { WorkspaceThemeConfig } from './types'

const CACHE_KEY = 'gs_workspace_theme'

/** Thème de l'espace tel que le serveur l'a renvoyé (null : thème par défaut). */
export const workspaceTheme = ref<WorkspaceThemeConfig | null>(null)

function readCache(): WorkspaceThemeConfig | null {
  try {
    const raw = localStorage.getItem(CACHE_KEY)
    return raw ? (JSON.parse(raw) as WorkspaceThemeConfig) : null
  } catch {
    return null
  }
}

function writeCache(config: WorkspaceThemeConfig | null) {
  try {
    if (config) localStorage.setItem(CACHE_KEY, JSON.stringify(config))
    else localStorage.removeItem(CACHE_KEY)
  } catch {
    /* stockage indisponible : le thème sera rechargé du serveur */
  }
}

/** Applique tout de suite le dernier thème connu (ou le thème par défaut). */
export function initWorkspaceTheme() {
  workspaceTheme.value = readCache()
  applyWorkspaceTheme(workspaceTheme.value)
}

/** Remplace le thème affiché (après un enregistrement ou un chargement). */
export function setWorkspaceTheme(config: WorkspaceThemeConfig | null) {
  workspaceTheme.value = config
  writeCache(config)
  applyWorkspaceTheme(config)
}

export async function reloadWorkspaceTheme() {
  try {
    const res = await getWorkspaceTheme()
    if (res?.success) setWorkspaceTheme(res.data ?? null)
  } catch {
    /* hors ligne ou ancien serveur : on garde le thème affiché */
  }
}

/** À appeler une fois (App.vue) : suit la connexion et le changement d'espace. */
export function useWorkspaceThemeSync() {
  const auth = useAuthStore()
  watch(
    () => (auth.isLoggedIn ? String(auth.effectiveTenantId ?? '') : ''),
    (tenantKey) => {
      if (tenantKey) void reloadWorkspaceTheme()
    },
    { immediate: true },
  )
}
