// Features of upstream WeKnora that Global-IT-SS hides from the interface.
// The backend code stays, unused, so upstream updates merge cleanly.
//
// - WeKnora Cloud: Tencent's hosted model and document parsing service.
// - MinerU and PaddleOCR-VL, hosted (OpenDataLab, Baidu AI Studio: documents
//   would leave the EU) and self-hosted: replaced by Docling and Mistral OCR.
// - Claw Skill: a help page for a third-party OpenClaw skill published on
//   ClawHub; the MCP server and the API cover external agents.
export const WEKNORA_CLOUD_ID = 'weknoracloud'

const HIDDEN_PARSER_ENGINES = new Set([
  WEKNORA_CLOUD_ID,
  'mineru',
  'mineru_cloud',
  'paddleocr_vl',
  'paddleocr_vl_cloud',
])

const HIDDEN_INTEGRATIONS = new Set(['claw', 'chrome'])

export function isHiddenProvider(id: string | null | undefined): boolean {
  return id === WEKNORA_CLOUD_ID
}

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
// document sources that only exist in China are hidden from the pickers. Model
// and web search vendors are not hidden: they move to a collapsed group
// « Autres fournisseurs » after the ones used in France. Nothing is deleted:
// the backend still serves every integration, and a channel or source that a
// tenant configured before stays listed, marked « masqué dans ce déploiement ».
//
// Runtime switch: SHOW_CHINA_INTEGRATIONS=true (frontend container env,
// written to config.js by docker-entrypoint.sh) shows them again. Default:
// hidden.
// ---------------------------------------------------------------------------

/** Messaging channels (internal/im/*) that only work with Chinese platforms. */
export const CHINA_IM_PLATFORMS: readonly string[] = [
  'wechat',
  'wecom',
  'dingtalk',
  'feishu',
  'qqbot',
  'yunzhijia',
]

/**
 * Data source connectors (internal/datasource/connector/*) for Chinese
 * services. Lark and Lark Drive, Feishu's international cloud, stay visible.
 */
export const CHINA_DATASOURCE_TYPES: readonly string[] = [
  'feishu',
  'feishu_drive',
  'dingtalk',
  'yuque',
  'ima',
]

/**
 * Model vendors (internal/models/providers) aimed at China. Hidden from the
 * picker, except the vendor of the model being edited: a saved one keeps working.
 */
export const CHINA_MODEL_PROVIDERS: readonly string[] = [
  'aliyun',
  'zhipu',
  'volcengine',
  'hunyuan',
  'siliconflow',
  'qianfan',
  'qiniu',
  'moonshot',
  'minimax',
  'lkeap',
  'modelscope',
  'longcat',
  'mimo',
  'deepseek',
  WEKNORA_CLOUD_ID,
]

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

/** Web search vendors (internal/infrastructure/web_search) aimed at China. */
export const CHINA_WEB_SEARCH_PROVIDERS: readonly string[] = [
  'baidu',
  'zhipu',
  'metaso',
  'bocha',
  'deepseek',
]

/**
 * Where a vendor's default endpoint sends the data, as an i18n key suffix
 * under hiddenIntegrations.dataLocation. Filled only when the vendor's default
 * API host (internal/models/providers) is plainly in mainland China; other
 * vendors have regional or customer-chosen endpoints and get no line.
 */
export const MODEL_PROVIDER_DATA_LOCATION: Readonly<Record<string, 'china'>> = {
  aliyun: 'china', // dashscope.aliyuncs.com
  zhipu: 'china', // open.bigmodel.cn
  volcengine: 'china', // ark.cn-beijing.volces.com
  hunyuan: 'china', // api.hunyuan.cloud.tencent.com
  siliconflow: 'china', // api.siliconflow.cn
  qianfan: 'china', // qianfan.baidubce.com
  lkeap: 'china', // api.lkeap.cloud.tencent.com
  modelscope: 'china', // api-inference.modelscope.cn
}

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

export interface ProviderGroupOptions extends VisibilityOptions {
  /** Vendor of the entry being edited: never dropped. */
  current?: string | null
}

export interface ProviderGroups<T> {
  /** Shown first. */
  main: T[]
  /** Collapsed group: the China vendors when shown, else only the current one. */
  others: T[]
}

/**
 * Splits model vendors: preferred ones first (PREFERRED_MODEL_PROVIDERS
 * order), then the remaining non-China ones in the order received. The China
 * ones are dropped unless SHOW_CHINA_INTEGRATIONS is on; `current` always stays.
 */
export function groupModelProviders<T extends { value: string }>(
  providers: readonly T[] | null | undefined,
  opts?: ProviderGroupOptions,
): ProviderGroups<T> {
  const list = providers ?? []
  const rank = (id: string) => {
    const i = PREFERRED_MODEL_PROVIDERS.indexOf(id)
    return i === -1 ? PREFERRED_MODEL_PROVIDERS.length : i
  }
  const main = list
    .map((p, index) => ({ p, index }))
    .filter(({ p }) => !CHINA_MODEL_PROVIDERS.includes(p.value))
    .sort((a, b) => rank(a.p.value) - rank(b.p.value) || a.index - b.index)
    .map(({ p }) => p)
  const others = list.filter(
    (p) => CHINA_MODEL_PROVIDERS.includes(p.value) && (chinaShown(opts) || p.value === opts?.current),
  )
  return { main, others }
}

/** Splits web search vendors: China ones are dropped like in groupModelProviders. */
export function groupWebSearchProviders<T extends { id: string }>(
  providers: readonly T[] | null | undefined,
  opts?: ProviderGroupOptions,
): ProviderGroups<T> {
  const list = providers ?? []
  return {
    main: list.filter((p) => !CHINA_WEB_SEARCH_PROVIDERS.includes(p.id)),
    others: list.filter(
      (p) => CHINA_WEB_SEARCH_PROVIDERS.includes(p.id) && (chinaShown(opts) || p.id === opts?.current),
    ),
  }
}

/**
 * Whether the collapsed group must be open: the user opened it, the current
 * value sits in it (editing an existing model), or a search is typed.
 */
export function othersGroupOpen(
  others: readonly { value?: string; id?: string }[],
  state: { expanded?: boolean; current?: string | null; query?: string | null },
): boolean {
  if (state.expanded) return true
  if (state.query && state.query.trim()) return true
  const current = state.current
  return !!current && others.some((p) => (p.value ?? p.id) === current)
}

/** i18n key of the data-location line for a model vendor, or ''. */
export function modelProviderDataLocationKey(id: string | null | undefined): string {
  const where = id ? MODEL_PROVIDER_DATA_LOCATION[id] : undefined
  return where ? `hiddenIntegrations.dataLocation.${where}` : ''
}
