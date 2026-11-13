<template>
  <div class="gs-ui cost-prices">
    <div class="section-header">
      <h2>{{ t('costDashboard.pricesTitle') }}</h2>
      <p class="section-description">{{ t('costDashboard.pricesDescription') }}</p>
    </div>
    <!-- Price list -->
    <div class="currency-row">
      <span>{{ t('costDashboard.currency') }}</span>
      <GsSelect v-model="config.currency" :options="currencyOptions" size="sm" class="currency-select" />
    </div>
    <GsDataTable row-key="id" :data="priceRows" :columns="priceColumns" size="small" :empty="t('costDashboard.noModels')">
      <template #name="{ row }">
        {{ row.name }}
        <Badge variant="info" v-if="row.used" class="used-tag">
          {{ t('costDashboard.used') }}
        </Badge>
      </template>
      <template #input="{ row }">
        <NumberField v-model="prices[row.id].input_per_million" :min="0" :max="10000" :format-options="{ maximumFractionDigits: 4 }" class="price-input"><NumberFieldContent><NumberFieldInput /></NumberFieldContent></NumberField>
      </template>
      <template #output="{ row }">
        <NumberField v-model="prices[row.id].output_per_million" :min="0" :max="10000" :format-options="{ maximumFractionDigits: 4 }" class="price-input"><NumberFieldContent><NumberFieldInput /></NumberFieldContent></NumberField>
      </template>
    </GsDataTable>
    <!-- Monthly budget -->
    <div class="budget">
      <h3>{{ t('costDashboard.budget.title') }}</h3>
      <p class="section-description">{{ t('costDashboard.budget.description') }}</p>
      <div class="budget-row">
        <span>{{ t('costDashboard.budget.amount', { currency: config.currency }) }}</span>
        <NumberField v-model="config.monthly_budget" :min="0" :max="10000000" :format-options="{ maximumFractionDigits: 2 }" class="price-input"><NumberFieldContent><NumberFieldInput :placeholder="t('costDashboard.budget.none')" /></NumberFieldContent></NumberField>
      </div>
      <RadioGroup class="budget-actions flex flex-wrap gap-x-4 gap-y-2" v-model="config.budget_action">
        <Label class="flex items-center gap-2 font-normal"><RadioGroupItem value="log" />{{ t('costDashboard.budget.log') }}</Label>
        <Label class="flex items-center gap-2 font-normal"><RadioGroupItem value="block" />{{ t('costDashboard.budget.block') }}</Label>
      </RadioGroup>
    </div>
    <div class="actions">
      <Button :disabled="(!dirty) || (saving)" @click="savePrices"><Spinner v-if="saving" />
        {{ t('costDashboard.savePrices') }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { NumberField, NumberFieldContent, NumberFieldDecrement, NumberFieldIncrement, NumberFieldInput } from '@/components/ui/number-field'
import GsDataTable from '@/components/gs/GsDataTable.vue'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import { computed, onMounted, reactive, ref, watch } from 'vue'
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

const nextConfig = (): CostConfig => ({
  currency: config.currency,
  prices: cleanPrices(prices),
  monthly_budget: Math.max(0, Number(config.monthly_budget) || 0),
  budget_action: config.budget_action === 'block' ? 'block' : 'log',
})
const dirty = computed(() => JSON.stringify(nextConfig()) !== JSON.stringify(savedConfig.value))

const applyConfig = (cfg: CostConfig) => {
  savedConfig.value = {
    currency: cfg.currency || 'EUR',
    prices: cleanPrices(cfg.prices || {}),
    monthly_budget: Math.max(0, Number(cfg.monthly_budget) || 0),
    budget_action: cfg.budget_action === 'block' ? 'block' : 'log',
  }
  config.currency = savedConfig.value.currency
  config.monthly_budget = savedConfig.value.monthly_budget
  config.budget_action = savedConfig.value.budget_action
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
    toast.error(t('costDashboard.loadFailed', { message: e?.message || '' }))
  }
}

const savePrices = async () => {
  saving.value = true
  try {
    const res = await updateCostConfig(nextConfig())
    applyConfig(res.data)
    toast.success(t('costDashboard.pricesSaved'))
  } catch (e: any) {
    toast.error(t('costDashboard.saveFailed', { message: e?.message || '' }))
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

.budget {
  margin-top: 24px;

  h3 {
    margin: 0 0 4px;
    font-size: var(--app-text-lg);
  }
}

.budget-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 0;
}

.budget-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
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
