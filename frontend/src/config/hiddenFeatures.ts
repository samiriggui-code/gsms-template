// Features of upstream WeKnora that Global-IT-SS hides from the interface.
// The backend code stays, unused, so upstream updates merge cleanly.
//
// - MinerU and PaddleOCR-VL, self-hosted: replaced by Docling and Mistral OCR.
//   (Their hosted variants and WeKnora Cloud were removed from the code.)
// - Claw Skill: a help page for a third-party OpenClaw skill published on
//   ClawHub; the MCP server and the API cover external agents.
const HIDDEN_PARSER_ENGINES = new Set([
  'mineru',
  'paddleocr_vl',
])

const HIDDEN_INTEGRATIONS = new Set(['claw'])

export function isHiddenParserEngine(name: string | null | undefined): boolean {
  return !!name && HIDDEN_PARSER_ENGINES.has(name)
}

export function isHiddenIntegration(key: string): boolean {
  return HIDDEN_INTEGRATIONS.has(key)
}

// Only the screens where an engine is chosen or configured hide it. Upload
// checks keep the full list: a rule stored before the hiding still parses.
export function selectableParserEngines<T extends { Name: string }>(engines: T[] | null | undefined): T[] {
  return (engines ?? []).filter((e) => !isHiddenParserEngine(e.Name))
}

// ---------------------------------------------------------------------------
// Integrations that only make sense in China (French deployment).
//
// This deployment targets French users. Messaging channels and
// document sources that only exist in China are hidden from the pickers. The
// backend still serves them, and a channel or source that a tenant configured
// before stays listed, marked « masqué dans ce déploiement ». (Chinese model
// and web search vendors, and the WeChat, WeCom, DingTalk, Feishu/Lark, QQ Bot,
// Yunzhijia, Yuque and IMA integrations, were removed from the code altogether.)
//
// Runtime switch: SHOW_CHINA_INTEGRATIONS=true (frontend container env,
// written to config.js by docker-entrypoint.sh) shows them again. Default:
// hidden.
// ---------------------------------------------------------------------------

/** Messaging channels (internal/im/*) that only work with Chinese platforms. */
export const CHINA_IM_PLATFORMS: readonly string[] = []

/** Data source connectors (internal/datasource/connector/*) for Chinese services. */
export const CHINA_DATASOURCE_TYPES: readonly string[] = []

/** Vendors shown first in the model picker, in this order. */
export const PREFERRED_MODEL_PROVIDERS: readonly string[] = [
  'openrouter',
  'anthropic',
  'openai',
  'generic',
  'jina',
  'cohere',
  'gemini',
  'azure_openai',
  'elevenlabs',
]

type RuntimeFlags = { SHOW_CHINA_INTEGRATIONS?: boolean | string }

function readFlag(value: unknown): boolean | undefined {
  if (typeof value === 'boolean') return value
  if (typeof value === 'string') {
    const v = value.trim().toLowerCase()
    if (v === 'true' || v === '1' || v === 'yes') return true
    if (v === 'false' || v === '0' || v === 'no') return false
  }
  return undefined
}

/** Whether this deployment shows the China-only integrations (default: no). */
export function showChinaIntegrations(): boolean {
  const runtime = typeof window !== 'undefined'
    ? (window as Window & { __RUNTIME_CONFIG__?: RuntimeFlags }).__RUNTIME_CONFIG__?.SHOW_CHINA_INTEGRATIONS
    : undefined
  const buildTime = (import.meta as { env?: Record<string, unknown> }).env?.VITE_SHOW_CHINA_INTEGRATIONS
  return readFlag(runtime) ?? readFlag(buildTime) ?? false
}

export interface VisibilityOptions {
  /** Overrides the deployment switch (tests). */
  showChina?: boolean
}

function chinaShown(opts?: VisibilityOptions): boolean {
  return opts?.showChina ?? showChinaIntegrations()
}

export function isHiddenIMPlatform(platform: string | null | undefined, opts?: VisibilityOptions): boolean {
  return !!platform && CHINA_IM_PLATFORMS.includes(platform) && !chinaShown(opts)
}

export function isHiddenDataSourceType(type: string | null | undefined, opts?: VisibilityOptions): boolean {
  return !!type && CHINA_DATASOURCE_TYPES.includes(type) && !chinaShown(opts)
}

/**
 * Channel platforms offered in the picker. `current` (the platform of the
 * channel being edited) always stays, so an existing channel still shows
 * its platform.
 */
export function selectableIMPlatforms<T extends { value: string }>(
  options: readonly T[],
  current?: string | null,
  opts?: VisibilityOptions,
): T[] {
  return options.filter((o) => (!!current && o.value === current) || !isHiddenIMPlatform(o.value, opts))
}

/** Connector types offered in the picker; `current` always stays. */
export function selectableDataSourceTypes<T extends { type: string }>(
  defs: readonly T[],
  current?: string | null,
  opts?: VisibilityOptions,
): T[] {
  return defs.filter((d) => (!!current && d.type === current) || !isHiddenDataSourceType(d.type, opts))
}

/**
 * Model vendors in picker order: preferred ones first (PREFERRED_MODEL_PROVIDERS
 * order), then the others in the order received.
 */
export function sortModelProviders<T extends { value: string }>(
  providers: readonly T[] | null | undefined,
): T[] {
  const rank = (id: string) => {
    const i = PREFERRED_MODEL_PROVIDERS.indexOf(id)
    return i === -1 ? PREFERRED_MODEL_PROVIDERS.length : i
  }
  return (providers ?? [])
    .map((p, index) => ({ p, index }))
    .sort((a, b) => rank(a.p.value) - rank(b.p.value) || a.index - b.index)
    .map(({ p }) => p)
}
