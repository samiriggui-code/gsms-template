<template>
  <div class="gs-ui w-full">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <ToggleGroup :model-value="String(days)" type="single" variant="outline" size="sm"
        :aria-label="t('costDashboard.title')" @update:model-value="onPeriod">
        <ToggleGroupItem v-for="p in COST_PERIODS" :key="p" :value="String(p)" class="px-3">
          {{ t('costDashboard.lastDays', { count: p }) }}
        </ToggleGroupItem>
      </ToggleGroup>
      <Button variant="ghost" size="sm" :disabled="loading" @click="load">
        <Spinner v-if="loading" />
        <RefreshCwIcon v-else />
        {{ t('costDashboard.refresh') }}
      </Button>
    </div>

    <Alert v-if="error" variant="destructive" class="mb-3">
      <CircleAlertIcon />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>

    <div v-if="!dash && loading" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <Skeleton v-for="n in 4" :key="n" class="h-[92px] rounded-lg" />
    </div>

    <!-- Espace neuf ou période sans activité -->
    <Empty v-else-if="dash && !dash.totals.answers" class="border border-dashed">
      <EmptyHeader>
        <EmptyMedia variant="icon"><ChartColumnIcon /></EmptyMedia>
        <EmptyTitle>{{ t('pilotage.empty.costsTitle') }}</EmptyTitle>
        <EmptyDescription>{{ t('pilotage.empty.costsDescription') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>

    <template v-else-if="dash">
      <div class="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Card v-for="tile in tiles" :key="tile.key" class="gap-1 px-4 py-3.5">
          <span class="text-xs text-muted-foreground sm:text-sm">{{ tile.label }}</span>
          <span class="text-2xl font-semibold tabular-nums text-foreground sm:text-3xl">{{ tile.value }}</span>
          <span class="min-h-4 text-xs text-muted-foreground">{{ tile.sub }}</span>
        </Card>
      </div>

      <!-- Plafond mensuel de l'espace (réglé dans Paramètres → Coûts) -->
      <div v-if="monthBudget !== null" class="mb-3">
        <div class="mb-1 text-sm">
          {{ t('costDashboard.budget.progress', {
            spent: money(dash.month_spent || 0, dash.currency, locale),
            budget: money(dash.monthly_budget || 0, dash.currency, locale),
          }) }}
        </div>
        <Progress :model-value="Math.min(monthBudget, 100)" :class="budgetTone"
          :aria-label="t('costDashboard.budget.progress', {
            spent: money(dash.month_spent || 0, dash.currency, locale),
            budget: money(dash.monthly_budget || 0, dash.currency, locale),
          })" />
      </div>

      <Alert v-if="dash.unpriced_models?.length" class="mb-3">
        <CircleAlertIcon />
        <AlertDescription class="block">
          {{ t('costDashboard.unpriced', { models: dash.unpriced_models.map((m) => m.label).join(', ') }) }}
          <Button variant="link" class="h-auto p-0" @click="openPrices">{{ t('costDashboard.setPrices') }}</Button>
        </AlertDescription>
      </Alert>
      <p v-if="dash.answers_without_usage" class="text-sm text-muted-foreground">
        {{ t('costDashboard.withoutUsage', { count: dash.answers_without_usage }) }}
      </p>

      <h3 class="mt-6 mb-2 text-base font-semibold text-foreground">
        {{ hasPrices ? t('costDashboard.dailyCost') : t('costDashboard.dailyTokens') }}
      </h3>
      <div role="img" :aria-label="t('costDashboard.chartLabel')">
        <ChartContainer :config="chartConfig" class="aspect-auto h-[180px] w-full">
          <VisXYContainer :data="chartData" :padding="{ top: 8 }" :y-domain="[0, 1]">
            <VisStackedBar :x="(d: ChartDatum) => d.i" :y="(d: ChartDatum) => d.ratio"
              color="var(--color-value)" :rounded-corners="3" :bar-padding="0.15" :bar-max-width="24" />
            <VisAxis type="x" :x="(d: ChartDatum) => d.i" :tick-values="edgeTicks" :tick-format="tickLabel"
              :tick-line="false" :domain-line="true" :grid-line="false" />
            <ChartTooltip :triggers="tooltipTriggers" />
          </VisXYContainer>
        </ChartContainer>
      </div>

      <div class="grid gap-x-6 lg:grid-cols-2 xl:grid-cols-3">
        <div v-for="b in breakdowns" :key="b.key" class="min-w-0">
          <h3 class="mt-6 mb-2 text-base font-semibold text-foreground">{{ b.title }}</h3>
          <div class="overflow-x-auto rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead />
                  <TableHead class="text-right">{{ t('costDashboard.columns.answers') }}</TableHead>
                  <TableHead class="text-right">{{ t('costDashboard.columns.tokens') }}</TableHead>
                  <TableHead class="text-right">{{ t('costDashboard.columns.cost') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="row in b.rows" :key="row.key">
                  <TableCell class="max-w-[220px] truncate">{{ b.label(row) }}</TableCell>
                  <TableCell class="text-right tabular-nums">{{ row.answers.toLocaleString(locale) }}</TableCell>
                  <TableCell class="text-right tabular-nums">{{ compactNumber(row.total_tokens, locale) }}</TableCell>
                  <TableCell class="text-right tabular-nums">
                    <span v-if="row.priced || row.cost">{{ money(row.cost, dash.currency, locale) }}</span>
                    <span v-else class="text-muted-foreground">–</span>
                  </TableCell>
                </TableRow>
                <TableEmpty v-if="!b.rows.length" :colspan="4">{{ t('costDashboard.empty') }}</TableEmpty>
              </TableBody>
            </Table>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { VisAxis, VisStackedBar, VisXYContainer } from '@unovis/vue'
import { StackedBar } from '@unovis/ts'
import { ChartColumnIcon, CircleAlertIcon, RefreshCwIcon } from '@lucide/vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { ChartContainer, ChartTooltip, type ChartConfig } from '@/components/ui/chart'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow,
} from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import {
  COST_PERIODS,
  barRatios,
  budgetPercent,
  cleanPrices,
  compactNumber,
  defaultCostConfig,
  getCostConfig,
  getUsageDashboard,
  money,
  type CostConfig,
  type UsageBucket,
  type UsageDashboard,
} from '@/api/costDashboard'

const { t, locale } = useI18n()
const authStore = useAuthStore()
const uiStore = useUIStore()
const router = useRouter()

const days = ref<number>(30)
const dash = ref<UsageDashboard | null>(null)
const loading = ref(false)
const error = ref('')

const hasPrices = computed(() => Object.keys(savedConfig.value.prices).length > 0)
const ratios = computed(() => (dash.value ? barRatios(dash.value.by_day, hasPrices.value) : []))
const monthBudget = computed(() => budgetPercent(dash.value?.month_spent, dash.value?.monthly_budget))
// Same thresholds as before: red from 100 %, orange from 80 %.
const budgetTone = computed(() => {
  const v = monthBudget.value ?? 0
  if (v >= 100) return 'bg-destructive/20 [&_[data-slot=progress-indicator]]:bg-destructive'
  if (v >= 80) return 'bg-warning/20 [&_[data-slot=progress-indicator]]:bg-warning'
  return ''
})

const onPeriod = (value: unknown) => {
  // A toggle group can be emptied by clicking the active item: keep the current period then.
  if (value) days.value = Number(value)
}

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

const tiles = computed(() => {
  const d = dash.value
  if (!d) return []
  return [
    {
      key: 'cost', label: t('costDashboard.tiles.cost'),
      value: hasPrices.value ? money(d.totals.cost, d.currency, locale.value) : '–',
      sub: hasPrices.value
        ? (d.totals.priced ? t('costDashboard.estimated') : t('costDashboard.partial'))
        : t('costDashboard.noPrices'),
    },
    {
      key: 'tokens', label: t('costDashboard.tiles.tokens'), value: compactNumber(d.totals.total_tokens, locale.value),
      sub: t('costDashboard.inOut', {
        input: compactNumber(d.totals.prompt_tokens, locale.value),
        output: compactNumber(d.totals.completion_tokens, locale.value),
      }),
    },
    {
      key: 'answers', label: t('costDashboard.tiles.answers'), value: d.totals.answers.toLocaleString(locale.value),
      sub: d.totals.answers
        ? t('costDashboard.perAnswer', { tokens: compactNumber(d.totals.total_tokens / d.totals.answers, locale.value) })
        : '',
    },
    {
      key: 'latency', label: t('costDashboard.tiles.latency'), value: seconds(d.avg_latency_ms),
      sub: t('costDashboard.p95', { value: seconds(d.p95_latency_ms) }),
    },
  ]
})

// Daily chart: same ratios as before (a day with answers keeps a visible bar).
interface ChartDatum { i: number; ratio: number; day: UsageBucket }
const chartConfig = { value: { label: '', color: 'var(--primary)' } } satisfies ChartConfig
const chartData = computed<ChartDatum[]>(() => (dash.value?.by_day ?? []).map((day, i) => ({
  i, day, ratio: Math.max(ratios.value[i] ?? 0, day.answers ? 0.02 : 0),
})))
const edgeTicks = computed(() => (chartData.value.length > 1 ? [0, chartData.value.length - 1] : [0]))
const tickLabel = (i: number) => dayLabel(dash.value?.by_day[i]?.key)

const escapeHtml = (s: string) =>
  s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c] as string))
const tooltipTriggers = computed(() => ({
  // unovis passes either the row or its wrapper { datum, index } (bar records since 1.6).
  [StackedBar.selectors.bar]: (raw: ChartDatum | { datum?: ChartDatum; index?: number }) => {
    const d = ('day' in raw ? raw : raw.datum ?? chartData.value[raw.index ?? -1]) as ChartDatum | undefined
    if (!d?.day) return ''
    const lines = [
      `<strong>${escapeHtml(dayLabel(d.day.key, true))}</strong>`,
      escapeHtml(t('costDashboard.tooltip.answers', { count: d.day.answers })),
      escapeHtml(t('costDashboard.tooltip.tokens', { value: compactNumber(d.day.total_tokens, locale.value) })),
    ]
    if (hasPrices.value && dash.value) lines.push(escapeHtml(money(d.day.cost, dash.value.currency, locale.value)))
    return '<div class="grid min-w-[150px] gap-0.5 rounded-lg border border-border bg-background px-2.5 py-2 '
      + `text-xs text-foreground shadow-xl">${lines.map((l) => `<span>${l}</span>`).join('')}</div>`
  },
}))

const KNOWN_CHANNELS = ['web', 'api', 'im', 'embed', 'mcp', 'automation', 'evaluation']
const channelLabel = (key: string) => {
  if (!key) return t('costDashboard.channels.other')
  return KNOWN_CHANNELS.includes(key) ? t(`costDashboard.channels.${key}`) : key
}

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

// The price list lives in Settings; only its currency and keys are read here.
const savedConfig = ref<CostConfig>(defaultCostConfig())
const loadPrices = async () => {
  try {
    const cfg = await getCostConfig()
    savedConfig.value = { currency: cfg?.data?.currency || 'EUR', prices: cleanPrices(cfg?.data?.prices || {}) }
  } catch {
    savedConfig.value = defaultCostConfig()
  }
}
const openPrices = () => {
  uiStore.openSettings()
  void router.push({ path: '/platform/settings', query: { section: 'costs' } })
}

const reload = () => {
  void loadPrices()
  void load()
}
watch(days, () => void load())
watch(() => authStore.effectiveTenantId, reload)
onMounted(reload)
</script>
