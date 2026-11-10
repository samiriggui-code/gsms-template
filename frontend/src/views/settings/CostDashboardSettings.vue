<template>
  <div class="cost-settings">
    <div class="section-header">
      <h2>{{ t('costDashboard.title') }}</h2>
      <p class="section-description">{{ t('costDashboard.description') }}</p>
    </div>

    <div class="filters">
      <t-radio-group v-model="days" variant="default-filled" size="small">
        <t-radio-button v-for="p in COST_PERIODS" :key="p" :value="p">
          {{ t('costDashboard.lastDays', { count: p }) }}
        </t-radio-button>
      </t-radio-group>
      <t-button variant="text" size="small" :loading="loading" @click="load">
        <template #icon><t-icon name="refresh" /></template>
        {{ t('costDashboard.refresh') }}
      </t-button>
    </div>

    <t-alert v-if="error" theme="error" :message="error" class="block" />

    <template v-if="dash">
      <div class="tiles">
        <div class="tile">
          <span class="tile-label">{{ t('costDashboard.tiles.cost') }}</span>
          <span class="tile-value">{{ hasPrices ? money(dash.totals.cost, dash.currency, locale) : '–' }}</span>
          <span class="tile-sub">
            {{ hasPrices ? (dash.totals.priced ? t('costDashboard.estimated') : t('costDashboard.partial'))
              : t('costDashboard.noPrices') }}
          </span>
        </div>
        <div class="tile">
          <span class="tile-label">{{ t('costDashboard.tiles.tokens') }}</span>
          <span class="tile-value">{{ compactNumber(dash.totals.total_tokens, locale) }}</span>
          <span class="tile-sub">
            {{ t('costDashboard.inOut', {
              input: compactNumber(dash.totals.prompt_tokens, locale),
              output: compactNumber(dash.totals.completion_tokens, locale),
            }) }}
          </span>
        </div>
        <div class="tile">
          <span class="tile-label">{{ t('costDashboard.tiles.answers') }}</span>
          <span class="tile-value">{{ dash.totals.answers.toLocaleString(locale) }}</span>
          <span class="tile-sub">
            {{ dash.totals.answers ? t('costDashboard.perAnswer', {
              tokens: compactNumber(dash.totals.total_tokens / dash.totals.answers, locale) }) : '' }}
          </span>
        </div>
        <div class="tile">
          <span class="tile-label">{{ t('costDashboard.tiles.latency') }}</span>
          <span class="tile-value">{{ seconds(dash.avg_latency_ms) }}</span>
          <span class="tile-sub">{{ t('costDashboard.p95', { value: seconds(dash.p95_latency_ms) }) }}</span>
        </div>
      </div>

      <t-alert v-if="dash.unpriced_models.length" theme="warning" class="block">
        <template #message>
          {{ t('costDashboard.unpriced', { models: dash.unpriced_models.map((m) => m.label).join(', ') }) }}
          <t-link theme="primary" @click="scrollToPrices">{{ t('costDashboard.setPrices') }}</t-link>
        </template>
      </t-alert>
      <p v-if="dash.answers_without_usage" class="muted">
        {{ t('costDashboard.withoutUsage', { count: dash.answers_without_usage }) }}
      </p>

      <h3 class="group-title">{{ hasPrices ? t('costDashboard.dailyCost') : t('costDashboard.dailyTokens') }}</h3>
      <div class="chart" role="img" :aria-label="t('costDashboard.chartLabel')">
        <div class="bars" :class="{ dense: dash.by_day.length > 40 }">
          <div v-for="(d, i) in dash.by_day" :key="d.key" class="bar-slot" @mouseenter="hover = i"
            @mouseleave="hover = -1">
            <div class="bar" :style="{ height: `${Math.max(ratios[i] * 100, d.answers ? 2 : 0)}%` }"
              :class="{ active: hover === i }" />
            <div v-if="hover === i" class="tooltip" :class="{ right: i > dash.by_day.length / 2 }">
              <strong>{{ dayLabel(d.key, true) }}</strong>
              <span>{{ t('costDashboard.tooltip.answers', { count: d.answers }) }}</span>
              <span>{{ t('costDashboard.tooltip.tokens', { value: compactNumber(d.total_tokens, locale) }) }}</span>
              <span v-if="hasPrices">{{ money(d.cost, dash.currency, locale) }}</span>
            </div>
          </div>
        </div>
        <div class="axis">
          <span>{{ dayLabel(dash.by_day[0]?.key) }}</span>
          <span>{{ dayLabel(dash.by_day[dash.by_day.length - 1]?.key) }}</span>
        </div>
      </div>

      <div class="breakdowns">
        <div v-for="b in breakdowns" :key="b.key" class="breakdown">
          <h3 class="group-title">{{ b.title }}</h3>
          <t-table row-key="key" :data="b.rows" :columns="columns" size="small" table-layout="auto"
            :empty="t('costDashboard.empty')">
            <template #label="{ row }">{{ b.label(row) }}</template>
            <template #answers="{ row }">{{ row.answers.toLocaleString(locale) }}</template>
            <template #tokens="{ row }">{{ compactNumber(row.total_tokens, locale) }}</template>
            <template #cost="{ row }">
              <span v-if="row.priced || row.cost">{{ money(row.cost, dash.currency, locale) }}</span>
              <span v-else class="muted">–</span>
            </template>
          </t-table>
        </div>
      </div>
    </template>

    <!-- Price list -->
    <h3 ref="pricesTitle" class="group-title prices-title">{{ t('costDashboard.pricesTitle') }}</h3>
    <p class="muted">{{ t('costDashboard.pricesDescription') }}</p>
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
  COST_PERIODS,
  barRatios,
  cleanPrices,
  compactNumber,
  defaultCostConfig,
  getCostConfig,
  getUsageDashboard,
  money,
  updateCostConfig,
  type CostConfig,
  type ModelPrice,
  type UsageBucket,
  type UsageDashboard,
} from '@/api/costDashboard'

const { t, locale } = useI18n()
const authStore = useAuthStore()

const days = ref<number>(30)
const dash = ref<UsageDashboard | null>(null)
const loading = ref(false)
const error = ref('')
const hover = ref(-1)

const hasPrices = computed(() => Object.keys(savedConfig.value.prices).length > 0)
const ratios = computed(() => (dash.value ? barRatios(dash.value.by_day, hasPrices.value) : []))

const tz = () => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await getUsageDashboard(days.value, tz())
    dash.value = res.data
  } catch (e: any) {
    error.value = t('costDashboard.loadFailed', { message: e?.message || '' })
  } finally {
    loading.value = false
  }
}

const seconds = (ms: number) =>
  ms ? `${(ms / 1000).toLocaleString(locale.value, { maximumFractionDigits: 1, minimumFractionDigits: 1 })} s` : '–'
const dayLabel = (key?: string, long = false) => {
  if (!key) return ''
  const date = new Date(`${key}T12:00:00`)
  return date.toLocaleDateString(locale.value, long
    ? { weekday: 'long', day: 'numeric', month: 'long' }
    : { day: 'numeric', month: 'short' })
}

const KNOWN_CHANNELS = ['web', 'api', 'im', 'embed', 'mcp', 'automation', 'evaluation']
const channelLabel = (key: string) => {
  if (!key) return t('costDashboard.channels.other')
  return KNOWN_CHANNELS.includes(key) ? t(`costDashboard.channels.${key}`) : key
}

const columns = computed(() => [
  { colKey: 'label', title: '' },
  { colKey: 'answers', title: t('costDashboard.columns.answers'), align: 'right' as const },
  { colKey: 'tokens', title: t('costDashboard.columns.tokens'), align: 'right' as const },
  { colKey: 'cost', title: t('costDashboard.columns.cost'), align: 'right' as const },
])

const breakdowns = computed(() => {
  if (!dash.value) return []
  return [
    { key: 'model', title: t('costDashboard.byModel'), rows: dash.value.by_model,
      label: (r: UsageBucket) => r.label || t('costDashboard.unknownModel') },
    { key: 'agent', title: t('costDashboard.byAgent'), rows: dash.value.by_agent,
      label: (r: UsageBucket) => r.label || t('costDashboard.noAgent') },
    { key: 'channel', title: t('costDashboard.byChannel'), rows: dash.value.by_channel,
      label: (r: UsageBucket) => channelLabel(r.key) },
  ]
})

// Price list.
const savedConfig = ref<CostConfig>(defaultCostConfig())
const config = reactive<CostConfig>(defaultCostConfig())
const prices = reactive<Record<string, ModelPrice>>({})
const models = ref<{ id: string; name: string }[]>([])
const saving = ref(false)
const pricesTitle = ref<HTMLElement | null>(null)

const currencyOptions = COST_CURRENCIES.map((c) => ({ label: c, value: c }))
const priceColumns = computed(() => [
  { colKey: 'name', title: t('costDashboard.columns.model') },
  { colKey: 'input', title: t('costDashboard.columns.input', { currency: config.currency }) },
  { colKey: 'output', title: t('costDashboard.columns.output', { currency: config.currency }) },
])

const priceRows = computed(() => {
  const used = new Set((dash.value?.by_model || []).map((m) => m.key))
  const rows = models.value.map((m) => ({ ...m, used: used.has(m.id) }))
  for (const m of dash.value?.by_model || []) {
    if (m.key && !rows.some((r) => r.id === m.key)) rows.push({ id: m.key, name: m.label || m.key, used: true })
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

const loadPrices = async () => {
  try {
    const [cfg, list] = await Promise.all([getCostConfig(), listModels('KnowledgeQA').catch(() => [])])
    applyConfig(cfg?.data || defaultCostConfig())
    models.value = (list || []).filter((m) => m.id).map((m) => ({ id: m.id as string, name: m.display_name || m.name }))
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
    await load()
  } catch (e: any) {
    MessagePlugin.error(t('costDashboard.saveFailed', { message: e?.message || '' }))
  } finally {
    saving.value = false
  }
}

const scrollToPrices = () => pricesTitle.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })

const reload = () => {
  void loadPrices()
  void load()
}
watch(days, () => void load())
watch(() => authStore.effectiveTenantId, reload)
onMounted(reload)
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.cost-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.filters {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.block {
  margin-bottom: 12px;
}

.tiles {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.tile {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 14px 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
}

.tile-label {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}

.tile-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--td-text-color-primary);
  font-variant-numeric: tabular-nums;
}

.tile-sub,
.muted {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-placeholder);
}

.group-title {
  margin: 24px 0 8px;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.chart {
  padding: 12px 0 0;
}

.bars {
  display: flex;
  align-items: flex-end;
  gap: 2px;
  height: 160px;
  border-bottom: 1px solid var(--td-component-stroke);
}

.bar-slot {
  position: relative;
  flex: 1;
  height: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  cursor: default;
}

.bar {
  width: 100%;
  max-width: 24px;
  border-radius: 4px 4px 0 0;
  background: var(--td-brand-color);
  opacity: 0.85;
  transition: opacity 0.15s;

  &.active {
    opacity: 1;
  }
}

.bars.dense .bar {
  border-radius: 2px 2px 0 0;
}

.tooltip {
  position: absolute;
  bottom: calc(100% + 6px);
  left: 0;
  z-index: 2;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 150px;
  padding: 8px 10px;
  font-size: var(--app-text-sm);
  white-space: nowrap;
  color: var(--td-text-color-primary);
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  box-shadow: var(--td-shadow-2);
  pointer-events: none;

  &.right {
    left: auto;
    right: 0;
  }
}

.axis {
  display: flex;
  justify-content: space-between;
  margin-top: 4px;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-placeholder);
}

.breakdowns {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(420px, 1fr));
  column-gap: 24px;
}

.prices-title {
  margin-top: 32px;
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
