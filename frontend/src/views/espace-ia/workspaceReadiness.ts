/**
 * Ce que l'espace offre à l'Espace IA, lu dans les réponses de l'API (rien n'est deviné ici) :
 * bases de connaissances, recherche web et connexion du navigateur.
 * Une valeur null veut dire « on ne sait pas » (lecture refusée, échouée ou en
 * cours) : elle ne cache ni ne bloque rien, le serveur garde le dernier mot.
 */
import type { ToolboxSection } from '@/config/toolbox'

export interface WorkspaceReadiness {
  /** Au moins une base de connaissances visible. */
  knowledge: boolean | null
  /** Au moins un fournisseur de recherche web configuré. */
  webSearch: boolean | null
  /** Connexion du navigateur proposée par ce serveur (GET /me/browser → enabled). */
  browser: boolean | null
}

export const UNKNOWN_READINESS: WorkspaceReadiness = Object.freeze({
  knowledge: null,
  webSearch: null,
  browser: null,
})

/** Longueur d'une liste rendue par l'API ({ data: [...] } ou tableau), null si la forme est inattendue. */
export function listPresence(response: unknown): boolean | null {
  const data = Array.isArray(response) ? response : (response as { data?: unknown } | null)?.data
  return Array.isArray(data) ? data.length > 0 : null
}

/**
 * Onglets de la Boîte à outils qui ne peuvent pas marcher dans cet espace, d'après l'API :
 * - la connexion du navigateur n'existe que si le serveur la propose (GET /me/browser → enabled).
 * Un état inconnu laisse l'onglet visible, comme les capacités de déploiement.
 */
export function toolboxSectionWorks(section: ToolboxSection, readiness: WorkspaceReadiness): boolean {
  if (section === 'browserconnection') return readiness.browser !== false
  return true
}

export type CapabilityState = 'ready' | 'setup' | 'unknown'

export interface AgentCapability {
  /** Clé des textes : espaceIa.toolbox.capabilities.<key>. */
  key: 'knowledge' | 'documents' | 'webSearch'
  icon: string
  state: CapabilityState
  /** Où aller pour la mettre en place. */
  setup?: 'knowledgeBases' | 'websearch'
}

const stateOf = (value: boolean | null): CapabilityState =>
  value === null ? 'unknown' : value ? 'ready' : 'setup'

/**
 * Ce que les agents savent faire : chercher et lire les documents, faire de la veille sur le web.
 */
export function agentCapabilities(readiness: WorkspaceReadiness): AgentCapability[] {
  return [
    { key: 'knowledge', icon: 'search', state: stateOf(readiness.knowledge), setup: 'knowledgeBases' },
    { key: 'documents', icon: 'file-paste', state: stateOf(readiness.knowledge), setup: 'knowledgeBases' },
    { key: 'webSearch', icon: 'internet', state: stateOf(readiness.webSearch), setup: 'websearch' },
  ]
}
