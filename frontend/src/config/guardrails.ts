// Mirrors internal/types/guardrails.go.
export type GuardrailsMode = 'off' | 'log' | 'block'

export const GUARDRAILS_MODES: GuardrailsMode[] = ['off', 'log', 'block']

export const GUARDRAILS_AUDIT_ACTION = 'guardrails.triggered'

export const MAX_GUARDRAILS_BLOCKED_TERMS = 200
export const MAX_GUARDRAILS_BLOCKED_TERM_LENGTH = 100
export const MAX_GUARDRAILS_BLOCKED_MESSAGE_LENGTH = 500

export type GuardrailsKind = 'injection' | 'blocked_term' | 'personal_data' | 'prompt_leak'

export interface GuardrailsConfig {
  mode: GuardrailsMode
  detect_injection: boolean
  mask_personal_data: boolean
  detect_prompt_leak: boolean
  blocked_terms: string[]
  /** Empty uses the default refusal. */
  blocked_message: string
}

export function defaultGuardrailsConfig(): GuardrailsConfig {
  return {
    mode: 'log',
    detect_injection: true,
    mask_personal_data: true,
    detect_prompt_leak: true,
    blocked_terms: [],
    blocked_message: '',
  }
}

/** One term per line, trimmed, without blanks or case-insensitive repeats. */
export function parseBlockedTerms(text: string): string[] {
  const seen = new Set<string>()
  const terms: string[] = []
  for (const line of text.split('\n')) {
    const term = line.split(/\s+/).filter(Boolean).join(' ')
    const key = term.toLowerCase()
    if (!term || seen.has(key)) continue
    seen.add(key)
    terms.push(term)
  }
  return terms
}

/** What an audit entry of a guardrails check holds in `details`. */
export interface GuardrailsAuditDetails {
  kinds?: GuardrailsKind[]
  findings?: { kind: GuardrailsKind; detail: string }[]
  channel?: string
  agent_id?: string
  excerpt?: string
}
