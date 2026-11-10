import { get, put } from '@/utils/request'
import type { CostConfig, UsageDashboard } from '@/config/costDashboard'

export * from '@/config/costDashboard'

export function getUsageDashboard(days: number, tz: string) {
  return get<{ success: boolean; data: UsageDashboard }>(
    `/api/v1/usage-dashboard?days=${days}&tz=${encodeURIComponent(tz)}`,
  )
}

export function getCostConfig() {
  return get<{ success: boolean; data: CostConfig }>('/api/v1/tenants/kv/cost-config')
}

export function updateCostConfig(config: CostConfig) {
  return put<{ success: boolean; data: CostConfig }>('/api/v1/tenants/kv/cost-config', config)
}
