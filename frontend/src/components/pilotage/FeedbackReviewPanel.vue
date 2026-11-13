<template>
  <div class="gs-ui w-full">
    <div class="mb-4 flex items-start gap-2.5 rounded-lg bg-muted px-4 py-3.5">
      <ThumbsUpIcon class="mt-0.5 size-4 shrink-0 text-primary" />
      <div>
        <p class="mb-1 text-base font-medium text-foreground">{{ t('answerFeedback.review.introTitle') }}</p>
        <p class="text-sm leading-relaxed text-muted-foreground">{{ t('answerFeedback.review.introDescription') }}</p>
      </div>
    </div>

    <!-- Espace neuf : aucun avis laissé -->
    <Empty v-if="loaded && !hasAnyFeedback" class="border border-dashed">
      <EmptyHeader>
        <EmptyMedia variant="icon"><ThumbsUpIcon /></EmptyMedia>
        <EmptyTitle>{{ t('pilotage.empty.feedbackTitle') }}</EmptyTitle>
        <EmptyDescription>{{ t('pilotage.empty.feedbackDescription') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>

    <template v-else>
      <div class="mb-4 grid grid-cols-3 gap-3 sm:flex sm:flex-wrap">
        <Card v-for="card in summaryCards" :key="card.key" class="gap-0.5 px-4 py-3 sm:min-w-[140px]">
          <span class="text-2xl font-semibold tabular-nums text-foreground">{{ card.value }}</span>
          <span class="text-xs text-muted-foreground sm:text-sm">{{ card.label }}</span>
        </Card>
      </div>

      <div class="mb-3 grid gap-2 sm:flex sm:flex-wrap">
        <Select v-model="ratingModel">
          <SelectTrigger class="w-full sm:w-[200px]" :aria-label="t('answerFeedback.review.columns.rating')">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="o in ratingOptions" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
          </SelectContent>
        </Select>
        <Select v-model="statusModel">
          <SelectTrigger class="w-full sm:w-[200px]" :aria-label="t('answerFeedback.review.columns.status')">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="o in statusOptions" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
          </SelectContent>
        </Select>
        <GsSearchSelect v-model="agentModel" :options="agentFilterOptions" class="sm:w-[200px]"
          :aria-label="t('answerFeedback.review.columns.agent')" />
      </div>

      <div class="overflow-x-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('answerFeedback.review.columns.date') }}</TableHead>
              <TableHead>{{ t('answerFeedback.review.columns.rating') }}</TableHead>
              <TableHead>{{ t('answerFeedback.review.columns.question') }}</TableHead>
              <TableHead>{{ t('answerFeedback.review.columns.comment') }}</TableHead>
              <TableHead>{{ t('answerFeedback.review.columns.agent') }}</TableHead>
              <TableHead>{{ t('answerFeedback.review.columns.status') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading && !items.length">
              <TableCell :colspan="6"><Skeleton class="h-6" /></TableCell>
            </TableRow>
            <TableRow v-for="row in items" :key="row.id" class="cursor-pointer" @click="openItem(row)">
              <TableCell>{{ formatDate(row.updated_at) }}</TableCell>
              <TableCell>
                <Badge :variant="row.rating === FEEDBACK_UP ? 'success' : 'destructive'">
                  <ThumbsUpIcon v-if="row.rating === FEEDBACK_UP" />
                  <ThumbsDownIcon v-else />
                  {{ row.rating === FEEDBACK_UP ? t('answerFeedback.review.up') : t('answerFeedback.review.down') }}
                </Badge>
              </TableCell>
              <TableCell class="max-w-[340px] truncate">{{ row.question || t('answerFeedback.review.noQuestion') }}</TableCell>
              <TableCell class="max-w-[340px] truncate text-muted-foreground">{{ row.comment }}</TableCell>
              <TableCell>{{ agentName(row.agent_id) }}</TableCell>
              <TableCell>
                <Badge :variant="tagVariant(statusTheme(row.status))">
                  {{ t(`answerFeedback.review.status.${row.status}`) }}
                </Badge>
              </TableCell>
            </TableRow>
            <TableEmpty v-if="!loading && !items.length" :colspan="6">{{ t('answerFeedback.review.empty') }}</TableEmpty>
          </TableBody>
        </Table>
      </div>

      <div v-if="pages > 1" class="mt-3 flex items-center justify-end gap-2">
        <span class="text-sm text-muted-foreground">{{ t('pilotage.pageOf', { page, pages }) }}</span>
        <Button variant="outline" size="icon-sm" :disabled="page <= 1 || loading" :aria-label="t('pilotage.previous')"
          @click="goPage(page - 1)">
          <ChevronLeftIcon />
        </Button>
        <Button variant="outline" size="icon-sm" :disabled="page >= pages || loading" :aria-label="t('pilotage.next')"
          @click="goPage(page + 1)">
          <ChevronRightIcon />
        </Button>
      </div>
    </template>

    <Sheet v-model:open="drawerVisible">
      <SheetContent side="right" class="w-full gap-0 overflow-y-auto sm:max-w-[640px]"
        @open-auto-focus="(e: Event) => e.preventDefault()">
        <SheetHeader class="border-b">
          <SheetTitle>{{ t('answerFeedback.review.detailTitle') }}</SheetTitle>
          <SheetDescription v-if="current" class="flex flex-wrap items-center gap-2">
            <Badge :variant="current.rating === FEEDBACK_UP ? 'success' : 'destructive'">
              {{ current.rating === FEEDBACK_UP ? t('answerFeedback.review.up') : t('answerFeedback.review.down') }}
            </Badge>
            <Badge :variant="tagVariant(statusTheme(current.status))">
              {{ t(`answerFeedback.review.status.${current.status}`) }}
            </Badge>
            <span>{{ agentName(current.agent_id || '') }} · {{ formatDate(current.updated_at) }}</span>
          </SheetDescription>
        </SheetHeader>

        <div v-if="current" class="flex flex-col gap-1.5 p-4">
          <h4 class="mt-2 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.question') }}</h4>
          <p class="whitespace-pre-wrap break-words text-sm leading-relaxed">
            {{ current.question || t('answerFeedback.review.noQuestion') }}
          </p>
          <h4 class="mt-3 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.answer') }}</h4>
          <p class="whitespace-pre-wrap break-words text-sm leading-relaxed">{{ current.answer }}</p>
          <template v-if="current.sources?.length">
            <h4 class="mt-3 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.sources') }}</h4>
            <p class="whitespace-pre-wrap break-words text-sm leading-relaxed">{{ current.sources.join(' · ') }}</p>
          </template>
          <template v-if="current.comment">
            <h4 class="mt-3 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.comment') }}</h4>
            <p class="whitespace-pre-wrap break-words text-sm leading-relaxed">{{ current.comment }}</p>
          </template>
          <template v-if="current.corrected_answer">
            <h4 class="mt-3 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.correctedAnswer') }}</h4>
            <p class="whitespace-pre-wrap break-words text-sm leading-relaxed">{{ current.corrected_answer }}</p>
          </template>

          <template v-if="current.question">
            <h4 class="mt-3 text-sm font-semibold text-foreground">{{ t('answerFeedback.review.referenceAnswer') }}</h4>
            <p class="text-xs text-muted-foreground">{{ t('answerFeedback.review.referenceHint') }}</p>
            <Textarea v-model="answerDraft" :maxlength="MAX_FEEDBACK_ANSWER" rows="3" class="max-h-64"
              :placeholder="t('answerFeedback.review.referencePlaceholder')" />

            <div class="mt-2 flex flex-col gap-2 sm:flex-row sm:items-center">
              <Select v-model="setId" :disabled="!setOptions.length">
                <SelectTrigger class="w-full sm:flex-1" :aria-label="t('answerFeedback.review.chooseSet')">
                  <SelectValue :placeholder="setOptions.length ? t('answerFeedback.review.chooseSet')
                    : t('answerFeedback.review.noSets')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="o in setOptions" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline" :disabled="!setId || !!acting" @click="toEval">
                <Spinner v-if="acting === 'eval'" />
                {{ t('answerFeedback.review.addToEval') }}
              </Button>
            </div>
            <div class="mt-2 flex flex-col gap-2 sm:flex-row sm:items-center">
              <Select v-model="baseId" :disabled="!baseOptions.length">
                <SelectTrigger class="w-full sm:flex-1" :aria-label="t('answerFeedback.review.chooseBase')">
                  <SelectValue :placeholder="baseOptions.length ? t('answerFeedback.review.chooseBase')
                    : t('answerFeedback.review.noBases')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="o in baseOptions" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline" :disabled="!baseId || !answerDraft.trim() || !!acting" @click="toFaq">
                <Spinner v-if="acting === 'faq'" />
                {{ t('answerFeedback.review.addToFaq') }}
              </Button>
            </div>
          </template>

          <div class="mt-4 flex justify-end">
            <Button v-if="current.status === 'new'" variant="ghost" :disabled="!!acting"
              @click="changeStatus('dismissed')">
              <Spinner v-if="acting === 'status'" />
              {{ t('answerFeedback.review.dismiss') }}
            </Button>
            <Button v-else variant="ghost" :disabled="!!acting" @click="changeStatus('new')">
              <Spinner v-if="acting === 'status'" />
              {{ t('answerFeedback.review.restore') }}
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { useI18n } from 'vue-i18n'
import { ChevronLeftIcon, ChevronRightIcon, ThumbsDownIcon, ThumbsUpIcon } from '@lucide/vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow,
} from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { tagVariant } from '@/lib/tagVariant'
import { listAgents } from '@/api/agent'
import { listEvalSets } from '@/api/evalSuite'
import { listKnowledgeBases } from '@/api/knowledge-base'
import {
  FEEDBACK_DOWN,
  FEEDBACK_UP,
  MAX_FEEDBACK_ANSWER,
  addFeedbackToEval,
  addFeedbackToFaq,
  listFeedback,
  referenceAnswer,
  setFeedbackStatus,
  type FeedbackSummary,
  type MessageFeedback,
} from '@/api/messageFeedback'

const PAGE_SIZE = 20
// A select item cannot carry an empty value: « all » is stored as '' in the filter, shown as this key.
const ALL = '__all'

const { t, locale } = useI18n()

const agents = ref<{ id: string; name: string }[]>([])
const agentName = (id?: string) => (id ? agents.value.find((a) => a.id === id)?.name || id : '')
const sets = ref<{ id: string; name: string }[]>([])
const bases = ref<{ id: string; name: string }[]>([])

const items = ref<MessageFeedback[]>([])
const summary = ref<FeedbackSummary>({ up: 0, down: 0, to_review: 0 })
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const loaded = ref(false)
const filter = reactive({ rating: 0, status: 'new', agent_id: '' })

const hasAnyFeedback = computed(() => summary.value.up + summary.value.down > 0)
const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))
const summaryCards = computed(() => [
  { key: 'up', value: summary.value.up, label: t('answerFeedback.review.upCount') },
  { key: 'down', value: summary.value.down, label: t('answerFeedback.review.downCount') },
  { key: 'review', value: summary.value.to_review, label: t('answerFeedback.review.toReviewCount') },
])

const ratingOptions = computed(() => [
  { label: t('answerFeedback.review.allRatings'), value: '0' },
  { label: t('answerFeedback.review.up'), value: String(FEEDBACK_UP) },
  { label: t('answerFeedback.review.down'), value: String(FEEDBACK_DOWN) },
])
const statusOptions = computed(() => [
  { label: t('answerFeedback.review.allStatuses'), value: ALL },
  ...(['new', 'eval', 'faq', 'dismissed'] as const).map((s) => ({
    label: t(`answerFeedback.review.status.${s}`), value: s as string,
  })),
])
const agentFilterOptions = computed(() => [
  { label: t('answerFeedback.review.allAgents'), value: '' },
  ...agents.value.map((a) => ({ label: a.name, value: a.id })),
])
const setOptions = computed(() => sets.value.map((s) => ({ label: s.name, value: s.id })))
const baseOptions = computed(() => bases.value.map((b) => ({ label: b.name, value: b.id })))

// Filter models: every change reloads from the first page, as before.
const ratingModel = computed({
  get: () => String(filter.rating),
  set: (v: string) => { filter.rating = Number(v); reload() },
})
const statusModel = computed({
  get: () => filter.status || ALL,
  set: (v: string) => { filter.status = v === ALL ? '' : v; reload() },
})
const agentModel = computed({
  get: () => filter.agent_id,
  set: (v: string) => { filter.agent_id = v; reload() },
})

const statusTheme = (status?: string) => {
  if (status === 'eval' || status === 'faq') return 'success'
  if (status === 'dismissed') return 'default'
  return 'warning'
}

const formatDate = (value?: string) => {
  if (!value) return ''
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' })
}

const load = async () => {
  loading.value = true
  try {
    const res = await listFeedback({ ...filter, page: page.value, page_size: PAGE_SIZE })
    items.value = res?.data?.items || []
    total.value = res?.data?.total || 0
    if (res?.data?.summary) summary.value = res.data.summary
  } catch (error: any) {
    toast.error(t('answerFeedback.review.loadFailed', { message: error?.message || '' }))
  } finally {
    loading.value = false
    loaded.value = true
  }
}

const reload = () => {
  page.value = 1
  void load()
}

const goPage = (n: number) => {
  page.value = n
  void load()
}

const loadChoices = async () => {
  const [agentRes, setRes, baseRes] = await Promise.allSettled([listAgents(), listEvalSets(), listKnowledgeBases()])
  if (agentRes.status === 'fulfilled') {
    agents.value = ((agentRes.value as any)?.data || []).map((a: any) => ({ id: a.id, name: a.name }))
  }
  if (setRes.status === 'fulfilled') {
    sets.value = (setRes.value?.data || []).map((s: any) => ({ id: s.id, name: s.name }))
  }
  if (baseRes.status === 'fulfilled') {
    bases.value = ((baseRes.value as any)?.data || [])
      .filter((kb: any) => kb.type === 'faq')
      .map((kb: any) => ({ id: kb.id, name: kb.name }))
  }
}

// Detail panel of one feedback.
const drawerVisible = ref(false)
const current = ref<MessageFeedback | null>(null)
const answerDraft = ref('')
const setId = ref('')
const baseId = ref('')
const acting = ref<'' | 'eval' | 'faq' | 'status'>('')

const openItem = (row: MessageFeedback) => {
  current.value = row
  answerDraft.value = referenceAnswer(row)
  setId.value = row.eval_set_id || sets.value[0]?.id || ''
  baseId.value = row.faq_base_id || bases.value[0]?.id || ''
  drawerVisible.value = true
}

const applyResult = (fb?: MessageFeedback) => {
  if (!fb) return
  current.value = fb
  void load()
}

const act = async (kind: 'eval' | 'faq' | 'status', run: () => Promise<{ data?: MessageFeedback } | undefined>) => {
  acting.value = kind
  try {
    const res = await run()
    applyResult(res?.data)
    toast.success(t('answerFeedback.review.done'))
  } catch (error: any) {
    toast.error(t('answerFeedback.review.actionFailed', { message: error?.message || '' }))
  } finally {
    acting.value = ''
  }
}

// Only a changed answer is sent, so the server keeps its own choice of
// reference answer otherwise.
const answerOverride = () => {
  const draft = answerDraft.value.trim()
  return current.value && draft !== referenceAnswer(current.value) ? draft : ''
}

const toEval = () => act('eval', () => addFeedbackToEval(current.value!.id, setId.value, answerOverride()))
const toFaq = () => act('faq', () => addFeedbackToFaq(current.value!.id, baseId.value, answerDraft.value.trim()))
const changeStatus = (status: 'new' | 'dismissed') =>
  act('status', () => setFeedbackStatus(current.value!.id, status))

onMounted(() => {
  void loadChoices()
  void load()
})
</script>
