import { get, put } from '@/utils/request'
import type { GuardrailsConfig } from '@/config/guardrails'

export * from '@/config/guardrails'

export function getTenantGuardrailsConfig() {
  return get<{ success: boolean; data: GuardrailsConfig }>('/api/v1/tenants/kv/guardrails-config')
}

export function updateTenantGuardrailsConfig(config: GuardrailsConfig) {
  return put<{ success: boolean; data: GuardrailsConfig }>('/api/v1/tenants/kv/guardrails-config', config)
}
