import { get, put } from '@/utils/request'
import type { ThemeVars, WorkspaceBrand, WorkspaceThemeConfig, WorkspaceThemeSite } from '@/theme/types'

/** Thème de couleurs de l'espace courant (null : thème par défaut). Lisible par tous les membres. */
export function getWorkspaceTheme() {
  return get<{ success: boolean; data: WorkspaceThemeConfig | null }>('/api/v1/tenants/current/ui-theme')
}

/** Applique un thème à tout l'espace (réservé aux admins). */
export function updateWorkspaceTheme(config: {
  preset_id: string
  custom?: { name: string; theme: ThemeVars; light: ThemeVars; dark: ThemeVars } | null
  /** Absent : le choix actuel est gardé. Réservé à l'administrateur système. */
  site?: WorkspaceThemeSite | null
  /** Absent : les images actuelles sont gardées ; champs vides : retour au logo GsKnora. */
  brand?: WorkspaceBrand | null
}) {
  return put<{ success: boolean; data: WorkspaceThemeConfig | null }>('/api/v1/tenants/current/ui-theme', config)
}
