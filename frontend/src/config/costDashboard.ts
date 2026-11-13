// Types and pure helpers of the cost dashboard (Settings → Costs).

export const COST_PERIODS = [7, 30, 90] as const
export const COST_CURRENCIES = ['EUR', 'USD', 'GBP', 'CHF'] as const

export interface ModelPrice {
  input_per_million: number
  output_per_million: number
}

export type BudgetAction = 'log' | 'block'

export interface CostConfig {
  currency: string
  prices: Record<string, ModelPrice>
  /** Most the workspace means to spend per calendar month; 0 = no cap. */
  monthly_budget?: number
  /** What happens once the budget is spent: record only, or refuse questions. */
  budget_action?: BudgetAction
}

export interface UsageBucket {
  key: string
  label: string
  answers: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  cost: number
  priced: boolean
}

export interface UsageDashboard {
  from: string
  to: string
  days: number
  currency: string
  totals: UsageBucket
  answers_without_usage: number
  avg_latency_ms: number
  p95_latency_ms: number
  unpriced_models: UsageBucket[]
  by_day: UsageBucket[]
  by_model: UsageBucket[]
  by_agent: UsageBucket[]
  by_channel: UsageBucket[]
  /** Set when the workspace has a monthly budget. */
  monthly_budget?: number
  month_spent?: number
}

export const defaultCostConfig = (): CostConfig => ({
  currency: 'EUR', prices: {}, monthly_budget: 0, budget_action: 'log',
})

/** Share of the monthly budget spent, 0 to 100, or null without a budget. */
export function budgetPercent(spent: number | undefined, budget: number | undefined): number | null {
  if (!budget || budget <= 0) return null
  return Math.min(100, Math.round(((spent || 0) / budget) * 100))
}

/** Keeps only the models with a price, as the server stores them. */
export function cleanPrices(prices: Record<string, Partial<ModelPrice>>): Record<string, ModelPrice> {
  const out: Record<string, ModelPrice> = {}
  for (const [id, p] of Object.entries(prices)) {
    const input = Number(p.input_per_million) || 0
    const output = Number(p.output_per_million) || 0
    if (!id.trim() || input < 0 || output < 0 || (input === 0 && output === 0)) continue
    out[id] = { input_per_million: input, output_per_million: output }
  }
  return out
}

/** 1 234 567 → "1,2 M", 12 345 → "12,3 k" in the given locale. */
export function compactNumber(value: number, locale = 'fr-FR'): string {
  return new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(value || 0)
}

/** An amount with enough decimals to show a small spend. */
export function money(value: number, currency: string, locale = 'fr-FR'): string {
  const digits = value > 0 && value < 0.1 ? 4 : 2
  try {
    return new Intl.NumberFormat(locale, {
      style: 'currency', currency, minimumFractionDigits: 2, maximumFractionDigits: digits,
    }).format(value || 0)
  } catch {
    return `${(value || 0).toFixed(digits)} ${currency}`
  }
}

/** Value a day bar shows: the cost when prices exist, otherwise tokens. */
export function dayValue(day: UsageBucket, byCost: boolean): number {
  return byCost ? day.cost : day.total_tokens
}

/** Height ratios (0 to 1) of the day bars. */
export function barRatios(days: UsageBucket[], byCost: boolean): number[] {
  const max = Math.max(0, ...days.map((d) => dayValue(d, byCost)))
  return days.map((d) => (max > 0 ? dayValue(d, byCost) / max : 0))
}
