import { get, put, post, del } from '@/utils/request'

// Kinds mirror internal/types/memory.go. profile and preference make up the
// block injected on every turn; fact and task are pulled in only when the
// current question matches them.
export type MemoryKind = 'profile' | 'preference' | 'fact' | 'task' | 'interest'
export type MemoryStatus = 'active' | 'superseded' | 'archived' | 'pending'
export type MemoryOrigin = 'explicit' | 'extracted' | 'manual'

export interface MemoryItem {
  id: string
  kind: MemoryKind
  content: string
  topic: string
  importance: number
  origin: MemoryOrigin
  status: MemoryStatus
  source_session_id: string
  source_message_id: string
  valid_from: string
  invalid_at: string | null
  superseded_by: string
  last_used_at: string | null
  use_count: number
  created_at: string
  updated_at: string
}

// MemorySettings is already merged server-side, so the UI never has to combine
// a workspace switch with a personal one itself.
export interface MemorySettings {
  workspace_enabled: boolean
  user_enabled: boolean
  effective: boolean
  write_mode: string
  item_count: number
  max_items: number
}

export interface MemoryConfig {
  enabled: boolean
  write_mode: 'explicit_only' | 'auto'
  extract_model_id: string
  max_items: number
  /** Debounce before distillation runs, in seconds. */
  extract_delay_seconds: number
  /** Floor between two distillation runs for one person, in seconds. */
  extract_min_interval_seconds: number
  /** Workspace-specific rules appended to the distillation prompt. */
  extract_instructions: string
  /** How many conversations must touch a topic before it becomes an interest. */
  interest_threshold: number
  /** Whether memory may shape retrieval, not only the answer prompt. */
  retrieval_conditioning: boolean
  /** Model used to score memory against a question. Blank = lexical matching only. */
  embedding_model_id: string
  /** Whether recall also matches on meaning, not only on wording. */
  vector_recall: boolean
  /** Shared memory scopes; missing scopes are off. */
  scopes?: Partial<Record<SharedMemoryScope, MemoryScopePolicy>>
  /** Layer 2: hand-made projects with an auto-maintained brief. */
  projects?: MemoryProjectsPolicy
  /** Layer 2: automatic themes grouping each memory space's notes. */
  themes?: MemoryThemesPolicy
  /** Model writing briefs and themes; blank falls back to the extraction model. */
  scene_model_id?: string
  /** Layer 3: each person's long-term profile and the team's operating doctrine. */
  persona?: MemoryPersonaPolicy
}

export interface MemoryPersonaPolicy {
  /** A profile for each person's memory. */
  enabled: boolean
  /** The team's operating doctrine; needs the team scope. */
  team: boolean
  /** Notes a space gains before its profile is reconsidered. */
  min_new_notes: number
}

/** Layer 3: the long-term profile of a memory space. */
export interface MemoryPersona {
  content: string
  /** Set when written by hand: never rewritten automatically until regenerated. */
  edited_at: string | null
  built_at: string | null
  checked_at: string | null
  last_error: string
  updated_at: string
}

export interface MemoryProjectsPolicy {
  enabled: boolean
  auto_update: boolean
  brief_rune_budget: number
}

export interface MemoryThemesPolicy {
  enabled: boolean
  max_themes: number
  rebuild_hours: number
  recall_max_themes: number
}

export interface MemoryProject {
  id: string
  name: string
  description: string
  agent_id: string
  brief: string
  brief_updated_at: string | null
  brief_edited_at: string | null
  pending_since: string | null
  last_error: string
  session_count: number
  created_at: string
  updated_at: string
}

export interface MemoryProjectRequest {
  name: string
  description: string
  agent_id: string
  /** Omit to leave the brief untouched. */
  brief?: string
}

export interface MemoryTheme {
  id: string
  title: string
  summary: string
  item_count: number
  updated_at: string
}

/** Shared scopes next to personal memory: the whole team, or one agent's users. */
export type SharedMemoryScope = 'workspace' | 'agent'
export type MemoryScopeMode = 'off' | 'explicit_only' | 'auto'

export interface MemoryScopePolicy {
  mode: MemoryScopeMode
  /** Proposed notes wait for an admin before being used. */
  require_approval: boolean
  max_items: number
  recall_max_items: number
  recall_rune_budget: number
}

// ---------------------------------------------------------------------------
// Personal memory. Every endpoint operates on the caller's own memory space,
// which the server derives from the request principal, so none of these take
// an owner parameter.
// ---------------------------------------------------------------------------

export function getMemorySettings() {
  return get<{ success: boolean; data: MemorySettings }>('/api/v1/memory/settings')
}

export function updateMemoryEnabled(enabled: boolean) {
  return put<{ success: boolean; data: MemorySettings }>('/api/v1/memory/settings', { enabled })
}

export function listMemoryItems(params: { status?: MemoryStatus; limit?: number; offset?: number } = {}) {
  const query = new URLSearchParams()
  if (params.status) query.set('status', params.status)
  if (params.limit != null) query.set('limit', String(params.limit))
  if (params.offset != null) query.set('offset', String(params.offset))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return get<{ success: boolean; data: MemoryItem[]; total: number }>(`/api/v1/memory/items${suffix}`)
}

/** Accept a memory the system inferred, so it starts being used. */
export function confirmMemoryItem(id: string) {
  return post<{ success: boolean; data: MemoryItem }>(`/api/v1/memory/items/${id}/confirm`, {})
}

/** Decline an inference. The refusal is remembered, so it is not re-proposed. */
export function rejectMemoryItem(id: string) {
  return post<{ success: boolean }>(`/api/v1/memory/items/${id}/reject`, {})
}

export function createMemoryItem(payload: { kind: MemoryKind; content: string; importance?: number }) {
  return post<{ success: boolean; data: MemoryItem }>('/api/v1/memory/items', payload)
}

export function updateMemoryItem(id: string, payload: { content: string; importance: number }) {
  return put<{ success: boolean; data: MemoryItem }>(
    `/api/v1/memory/items/${encodeURIComponent(id)}`,
    payload,
  )
}

export function deleteMemoryItem(id: string) {
  return del<{ success: boolean }>(`/api/v1/memory/items/${encodeURIComponent(id)}`)
}

export function clearMemoryItems() {
  return del<{ success: boolean; removed: number }>('/api/v1/memory/items')
}

export function exportMemoryItems() {
  return get<{ success: boolean; total: number; data: MemoryItem[] }>('/api/v1/memory/export')
}

/** Why a review changed nothing. Empty when it did change something. */
export type MemoryConsolidationSkip =
  | 'too_few_items'
  | 'no_candidates'
  | 'model_unavailable'
  | 'model_declined'

export interface MemoryConsolidationResult {
  merged: number
  demoted: number
  expired: number
  reviewed: number
  candidates: number
  skipped?: MemoryConsolidationSkip
}

/** Merge near-duplicates now, without waiting for the daily distillation pass. */
export function consolidateMemory() {
  return post<{ success: boolean; data: MemoryConsolidationResult }>('/api/v1/memory/consolidate', {})
}

export interface MemoryTopic {
  id: string
  topic: string
  aliases: string[]
  hits: number
  threshold: number
  last_seen_at: string
}

export function listMemoryTopics(params: { limit?: number; offset?: number } = {}) {
  const query = new URLSearchParams()
  if (params.limit != null) query.set('limit', String(params.limit))
  if (params.offset != null) query.set('offset', String(params.offset))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return get<{ success: boolean; data: MemoryTopic[]; total: number }>(`/api/v1/memory/topics${suffix}`)
}

/** Promote a counted topic into a long-term interest without waiting. */
export function promoteMemoryTopic(id: string) {
  return post<{ success: boolean; data: MemoryItem }>(
    `/api/v1/memory/topics/${encodeURIComponent(id)}/promote`,
    {},
  )
}

/** Stop tracking a topic. The refusal is remembered so it is not auto-promoted later. */
export function deleteMemoryTopic(id: string) {
  return del<{ success: boolean }>(`/api/v1/memory/topics/${encodeURIComponent(id)}`)
}

export interface MemoryDoc {
  id: string
  knowledge_id: string
  knowledge_base_id: string
  title: string
  hits: number
  last_used_at: string
}

export function listMemoryDocuments(params: { limit?: number; offset?: number } = {}) {
  const query = new URLSearchParams()
  if (params.limit != null) query.set('limit', String(params.limit))
  if (params.offset != null) query.set('offset', String(params.offset))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return get<{ success: boolean; data: MemoryDoc[]; total: number }>(`/api/v1/memory/documents${suffix}`)
}

/** Stop using one document as a personal retrieval signal. */
export function deleteMemoryDocument(id: string) {
  return del<{ success: boolean }>(`/api/v1/memory/documents/${encodeURIComponent(id)}`)
}

// ---------------------------------------------------------------------------
// Workspace configuration, stored on the tenant like the other KV configs.
// ---------------------------------------------------------------------------

export function getTenantMemoryConfig() {
  return get<{ success: boolean; data: MemoryConfig }>('/api/v1/tenants/kv/memory-config')
}

export function updateTenantMemoryConfig(config: MemoryConfig) {
  return put<{ success: boolean; data: MemoryConfig }>('/api/v1/tenants/kv/memory-config', config)
}

// ---------------------------------------------------------------------------
// Shared memory (team, agent), for workspace admins. The server confines every
// call to the caller's workspace; ref is the agent id for the agent scope.
// ---------------------------------------------------------------------------

function sharedPath(scope: SharedMemoryScope, suffix = '') {
  return `/api/v1/memory/shared/${scope}/items${suffix}`
}

function refQuery(ref?: string) {
  return ref ? `ref=${encodeURIComponent(ref)}` : ''
}

export function listSharedMemoryItems(
  scope: SharedMemoryScope,
  params: { ref?: string; status?: MemoryStatus | ''; limit?: number; offset?: number } = {},
) {
  const q = new URLSearchParams()
  if (params.ref) q.set('ref', params.ref)
  if (params.status) q.set('status', params.status)
  q.set('limit', String(params.limit ?? 50))
  q.set('offset', String(params.offset ?? 0))
  return get<{ success: boolean; data: MemoryItem[]; total: number }>(`${sharedPath(scope)}?${q.toString()}`)
}

export function createSharedMemoryItem(
  scope: SharedMemoryScope,
  ref: string | undefined,
  data: { kind: MemoryKind; content: string; importance: number },
) {
  const query = refQuery(ref)
  return post<{ success: boolean; data: MemoryItem }>(`${sharedPath(scope)}${query ? `?${query}` : ''}`, data)
}

export function updateSharedMemoryItem(
  scope: SharedMemoryScope,
  ref: string | undefined,
  id: string,
  data: { content: string; importance: number },
) {
  const query = refQuery(ref)
  return put<{ success: boolean; data: MemoryItem }>(
    `${sharedPath(scope, `/${encodeURIComponent(id)}`)}${query ? `?${query}` : ''}`,
    data,
  )
}

export function deleteSharedMemoryItem(scope: SharedMemoryScope, ref: string | undefined, id: string) {
  const query = refQuery(ref)
  return del<{ success: boolean }>(`${sharedPath(scope, `/${encodeURIComponent(id)}`)}${query ? `?${query}` : ''}`)
}

export function confirmSharedMemoryItem(scope: SharedMemoryScope, ref: string | undefined, id: string) {
  const query = refQuery(ref)
  return post<{ success: boolean; data: MemoryItem }>(
    `${sharedPath(scope, `/${encodeURIComponent(id)}/confirm`)}${query ? `?${query}` : ''}`,
    {},
  )
}

export function rejectSharedMemoryItem(scope: SharedMemoryScope, ref: string | undefined, id: string) {
  const query = refQuery(ref)
  return post<{ success: boolean }>(
    `${sharedPath(scope, `/${encodeURIComponent(id)}/reject`)}${query ? `?${query}` : ''}`,
    {},
  )
}

// ---------------------------------------------------------------------------
// Layer 2: projects (workspace) and themes (personal, and team for admins).
// ---------------------------------------------------------------------------

export function listMemoryProjects() {
  return get<{ success: boolean; data: MemoryProject[] }>('/api/v1/memory/projects')
}

export function getMemoryProject(id: string) {
  return get<{ success: boolean; data: { project: MemoryProject; session_ids: string[] } }>(
    `/api/v1/memory/projects/${encodeURIComponent(id)}`,
  )
}

export function createMemoryProject(data: MemoryProjectRequest) {
  return post<{ success: boolean; data: MemoryProject }>('/api/v1/memory/projects', data)
}

export function updateMemoryProject(id: string, data: MemoryProjectRequest) {
  return put<{ success: boolean; data: MemoryProject }>(`/api/v1/memory/projects/${encodeURIComponent(id)}`, data)
}

export function deleteMemoryProject(id: string) {
  return del<{ success: boolean }>(`/api/v1/memory/projects/${encodeURIComponent(id)}`)
}

export function rebuildMemoryProjectBrief(id: string) {
  return post<{ success: boolean }>(`/api/v1/memory/projects/${encodeURIComponent(id)}/rebuild`, {})
}

export function unlinkMemoryProjectSession(id: string, sessionId: string) {
  return del<{ success: boolean }>(
    `/api/v1/memory/projects/${encodeURIComponent(id)}/sessions/${encodeURIComponent(sessionId)}`,
  )
}

export function listMemoryThemes() {
  return get<{ success: boolean; data: MemoryTheme[] }>('/api/v1/memory/themes')
}

export function rebuildMemoryThemes() {
  return post<{ success: boolean }>('/api/v1/memory/themes/rebuild', {})
}

export function listTeamMemoryThemes() {
  return get<{ success: boolean; data: MemoryTheme[] }>('/api/v1/memory/shared/workspace/themes')
}

export function rebuildTeamMemoryThemes() {
  return post<{ success: boolean }>('/api/v1/memory/shared/workspace/themes/rebuild', {})
}

// Layer 3: the caller's long-term profile, or the team's doctrine (admins).
const personaPath = (team: boolean) => (team ? '/api/v1/memory/shared/workspace/persona' : '/api/v1/memory/persona')

export function getMemoryPersona(team = false) {
  return get<{ success: boolean; data: MemoryPersona | null }>(personaPath(team))
}

export function updateMemoryPersona(content: string, team = false) {
  return put<{ success: boolean; data: MemoryPersona }>(personaPath(team), { content })
}

export function rebuildMemoryPersona(team = false) {
  return post<{ success: boolean }>(`${personaPath(team)}/rebuild`, {})
}

export function deleteMemoryPersona(team = false) {
  return del<{ success: boolean }>(personaPath(team))
}
