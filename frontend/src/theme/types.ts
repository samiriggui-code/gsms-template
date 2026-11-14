/** Variables d'un thème, au format tweakcn / shadcn : noms sans « -- », valeurs CSS. */
export type ThemeVars = Record<string, string>

/** Un thème de couleurs : réglages communs + couleurs du clair et du sombre. */
export interface ColorThemePreset {
  id: string
  name: string
  /** Communs aux deux modes : radius, font-sans, font-mono, shadow-sm/md/lg… */
  theme: ThemeVars
  light: ThemeVars
  dark: ThemeVars
}

/** Thème de l'espace tel que le serveur le stocke (GET/PUT /tenants/current/ui-theme). */
export interface WorkspaceThemeConfig {
  preset_id: string
  custom?: { name: string; theme: ThemeVars; light: ThemeVars; dark: ThemeVars } | null
  /** Pages du site public (landing, documentation) habillées avec ce thème. Absent : aucune. */
  site?: WorkspaceThemeSite | null
}

/** Pages du site public qui prennent le thème de l'espace (un seul espace par page). */
export interface WorkspaceThemeSite {
  landing: boolean
  docs: boolean
}
