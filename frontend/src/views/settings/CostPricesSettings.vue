<template>
  <div class="cost-prices">
    <div class="section-header">
      <h2>{{ t('costDashboard.pricesTitle') }}</h2>
      <p class="section-description">{{ t('costDashboard.pricesDescription') }}</p>
    </div>
    <!-- Price list -->
    <div class="currency-row">
      <span>{{ t('costDashboard.currency') }}</span>
      <t-select v-model="config.currency" :options="currencyOptions" size="small" class="currency-select" />
    </div>
    <t-table row-key="id" :data="priceRows" :columns="priceColumns" size="small" table-layout="auto"
      :empty="t('costDashboard.noModels')">
      <template #name="{ row }">
        {{ row.name }}
        <t-tag v-if="row.used" size="small" variant="light" theme="primary" class="used-tag">
          {{ t('costDashboard.used') }}
        </t-tag>
      </template>
      <template #input="{ row }">
        <t-input-number v-model="prices[row.id].input_per_million" :min="0" :max="10000" :decimal-places="4"
          theme="normal" size="small" class="price-input" />
      </template>
      <template #output="{ row }">
        <t-input-number v-model="prices[row.id].output_per_million" :min="0" :max="10000" :decimal-places="4"
          theme="normal" size="small" class="price-input" />
      </template>
    </t-table>
    <div class="actions">
      <t-button theme="primary" :loading="saving" :disabled="!dirty" @click="savePrices">
        {{ t('costDashboard.savePrices') }}
      </t-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { listModels } from '@/api/model'
import {
  COST_CURRENCIES,
  cleanPrices,
  defaultCostConfig,
  getCostConfig,
  getUsageDashboard,
  updateCostConfig,
  type CostConfig,
  type ModelPrice,
} from '@/api/costDashboard'

const { t } = useI18n()
const authStore = useAuthStore()

const savedConfig = ref<CostConfig>(defaultCostConfig())
const config = reactive<CostConfig>(defaultCostConfig())
const prices = reactive<Record<string, ModelPrice>>({})
const models = ref<{ id: string; name: string }[]>([])
// Models used over the last 30 days come first, even when deleted since.
const used = ref<{ id: string; name: string }[]>([])
const saving = ref(false)

const currencyOptions = COST_CURRENCIES.map((c) => ({ label: c, value: c }))
const priceColumns = computed(() => [
  { colKey: 'name', title: t('costDashboard.columns.model') },
  { colKey: 'input', title: t('costDashboard.columns.input', { currency: config.currency }) },
  { colKey: 'output', title: t('costDashboard.columns.output', { currency: config.currency }) },
])

const priceRows = computed(() => {
  const usedIds = new Set(used.value.map((m) => m.id))
  const rows = models.value.map((m) => ({ ...m, used: usedIds.has(m.id) }))
  for (const m of used.value) {
    if (!rows.some((r) => r.id === m.id)) rows.push({ ...m, used: true })
  }
  for (const row of rows) {
    if (!prices[row.id]) prices[row.id] = { input_per_million: 0, output_per_million: 0 }
  }
  return rows.sort((a, b) => Number(b.used) - Number(a.used) || a.name.localeCompare(b.name))
})

const nextConfig = (): CostConfig => ({ currency: config.currency, prices: cleanPrices(prices) })
const dirty = computed(() => JSON.stringify(nextConfig()) !== JSON.stringify(savedConfig.value))

const applyConfig = (cfg: CostConfig) => {
  savedConfig.value = { currency: cfg.currency || 'EUR', prices: cleanPrices(cfg.prices || {}) }
  config.currency = savedConfig.value.currency
  for (const key of Object.keys(prices)) prices[key] = { input_per_million: 0, output_per_million: 0 }
  for (const [id, p] of Object.entries(savedConfig.value.prices)) prices[id] = { ...p }
}

const tz = () => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

const load = async () => {
  try {
    const [cfg, list, dash] = await Promise.all([
      getCostConfig(),
      listModels('KnowledgeQA').catch(() => []),
      getUsageDashboard(30, tz()).catch(() => null),
    ])
    applyConfig(cfg?.data || defaultCostConfig())
    models.value = (list || []).filter((m) => m.id).map((m) => ({ id: m.id as string, name: m.display_name || m.name }))
    used.value = (dash?.data?.by_model || []).filter((m) => m.key).map((m) => ({ id: m.key, name: m.label || m.key }))
  } catch (e: any) {
    MessagePlugin.error(t('costDashboard.loadFailed', { message: e?.message || '' }))
  }
}

const savePrices = async () => {
  saving.value = true
  try {
    const res = await updateCostConfig(nextConfig())
    applyConfig(res.data)
    MessagePlugin.success(t('costDashboard.pricesSaved'))
  } catch (e: any) {
    MessagePlugin.error(t('costDashboard.saveFailed', { message: e?.message || '' }))
  } finally {
    saving.value = false
  }
}

watch(() => authStore.effectiveTenantId, () => void load())
onMounted(() => void load())
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.cost-prices {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.currency-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 0 12px;
}

.currency-select {
  width: 100px;
}

.price-input {
  width: 130px;
}

.used-tag {
  margin-left: 6px;
}

.actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
