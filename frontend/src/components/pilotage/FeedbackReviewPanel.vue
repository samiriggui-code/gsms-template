<template>
  <div class="feedback-review">
    <div class="intro">
      <t-icon name="thumb-up" class="intro-icon" />
      <div>
        <p class="intro-title">{{ t('answerFeedback.review.introTitle') }}</p>
        <p class="intro-desc">{{ t('answerFeedback.review.introDescription') }}</p>
      </div>
    </div>

    <div class="summary">
      <div class="summary-card">
        <span class="summary-value">{{ summary.up }}</span>
        <span class="summary-label">{{ t('answerFeedback.review.upCount') }}</span>
      </div>
      <div class="summary-card">
        <span class="summary-value">{{ summary.down }}</span>
        <span class="summary-label">{{ t('answerFeedback.review.downCount') }}</span>
      </div>
      <div class="summary-card">
        <span class="summary-value">{{ summary.to_review }}</span>
        <span class="summary-label">{{ t('answerFeedback.review.toReviewCount') }}</span>
      </div>
    </div>

    <div class="filters">
      <t-select v-model="filter.rating" :options="ratingOptions" class="rating-filter" @change="reload" />
      <t-select v-model="filter.status" :options="statusOptions" class="rating-filter" @change="reload" />
      <t-select v-model="filter.agent_id" :options="agentFilterOptions" class="rating-filter" filterable @change="reload" />
    </div>

    <t-table row-key="id" :data="items" :columns="columns" :loading="loading" size="small" table-layout="auto" hover
      :empty="t('answerFeedback.review.empty')" :pagination="pagination" @page-change="onPage"
      @row-click="(ctx: any) => openItem(ctx.row)">
      <template #updated_at="{ row }">{{ formatDate(row.updated_at) }}</template>
      <template #rating="{ row }">
        <t-tag :theme="row.rating === FEEDBACK_UP ? 'success' : 'danger'" variant="light" size="small">
          {{ row.rating === FEEDBACK_UP ? t('answerFeedback.review.up') : t('answerFeedback.review.down') }}
        </t-tag>
      </template>
      <template #question="{ row }">
        <span class="clip">{{ row.question || t('answerFeedback.review.noQuestion') }}</span>
      </template>
      <template #comment="{ row }"><span class="clip muted">{{ row.comment }}</span></template>
      <template #agent="{ row }">{{ agentName(row.agent_id) }}</template>
      <template #status="{ row }">
        <t-tag :theme="statusTheme(row.status)" variant="light" size="small">
          {{ t(`answerFeedback.review.status.${row.status}`) }}
        </t-tag>
      </template>
    </t-table>

    <t-drawer v-model:visible="drawerVisible" size="640px" :header="t('answerFeedback.review.detailTitle')"
      :footer="false" attach="body" destroy-on-close>
      <div v-if="current" class="detail">
        <div class="detail-head">
          <t-tag :theme="current.rating === FEEDBACK_UP ? 'success' : 'danger'" variant="light">
            {{ current.rating === FEEDBACK_UP ? t('answerFeedback.review.up') : t('answerFeedback.review.down') }}
          </t-tag>
          <t-tag :theme="statusTheme(current.status)" variant="light">
            {{ t(`answerFeedback.review.status.${current.status}`) }}
          </t-tag>
          <span class="muted">{{ agentName(current.agent_id || '') }} · {{ formatDate(current.updated_at) }}</span>
        </div>

        <h4>{{ t('answerFeedback.review.question') }}</h4>
        <p class="review-block">{{ current.question || t('answerFeedback.review.noQuestion') }}</p>
        <h4>{{ t('answerFeedback.review.answer') }}</h4>
        <p class="review-block">{{ current.answer }}</p>
        <template v-if="current.sources?.length">
          <h4>{{ t('answerFeedback.review.sources') }}</h4>
          <p class="review-block">{{ current.sources.join(' · ') }}</p>
        </template>
        <template v-if="current.comment">
          <h4>{{ t('answerFeedback.review.comment') }}</h4>
          <p class="review-block">{{ current.comment }}</p>
        </template>
        <template v-if="current.corrected_answer">
          <h4>{{ t('answerFeedback.review.correctedAnswer') }}</h4>
          <p class="review-block">{{ current.corrected_answer }}</p>
        </template>

        <template v-if="current.question">
          <h4>{{ t('answerFeedback.review.referenceAnswer') }}</h4>
          <p class="muted hint">{{ t('answerFeedback.review.referenceHint') }}</p>
          <t-textarea v-model="answerDraft" :maxlength="MAX_FEEDBACK_ANSWER" :autosize="{ minRows: 3, maxRows: 10 }"
            :placeholder="t('answerFeedback.review.referencePlaceholder')" />

          <div class="action-row">
            <t-select v-model="setId" :options="setOptions" class="action-select"
              :placeholder="t('answerFeedback.review.chooseSet')" :empty="t('answerFeedback.review.noSets')" />
            <t-button theme="primary" variant="outline" :loading="acting === 'eval'" :disabled="!setId || !!acting"
              @click="toEval">
              {{ t('answerFeedback.review.addToEval') }}
            </t-button>
          </div>
          <div class="action-row">
            <t-select v-model="baseId" :options="baseOptions" class="action-select"
              :placeholder="t('answerFeedback.review.chooseBase')" :empty="t('answerFeedback.review.noBases')" />
            <t-button theme="primary" variant="outline" :loading="acting === 'faq'"
              :disabled="!baseId || !answerDraft.trim() || !!acting" @click="toFaq">
              {{ t('answerFeedback.review.addToFaq') }}
            </t-button>
          </div>
        </template>

        <div class="action-row end">
          <t-button v-if="current.status === 'new'" variant="text" :loading="acting === 'status'"
            :disabled="!!acting" @click="changeStatus('dismissed')">
            {{ t('answerFeedback.review.dismiss') }}
          </t-button>
          <t-button v-else variant="text" :loading="acting === 'status'" :disabled="!!acting"
            @click="changeStatus('new')">
            {{ t('answerFeedback.review.restore') }}
          </t-button>
        </div>
      </div>
    </t-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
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

const { t, locale } = useI18n()

const agents = ref<{ id: string; name: string }[]>([])
const agentName = (id: string) => (id ? agents.value.find((a) => a.id === id)?.name || id : '')
const sets = ref<{ id: string; name: string }[]>([])
const bases = ref<{ id: string; name: string }[]>([])

const items = ref<MessageFeedback[]>([])
const summary = ref<FeedbackSummary>({ up: 0, down: 0, to_review: 0 })
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const filter = reactive({ rating: 0, status: 'new', agent_id: '' })

const ratingOptions = computed(() => [
  { label: t('answerFeedback.review.allRatings'), value: 0 },
  { label: t('answerFeedback.review.up'), value: FEEDBACK_UP },
  { label: t('answerFeedback.review.down'), value: FEEDBACK_DOWN },
])
const statusOptions = computed(() => [
  { label: t('answerFeedback.review.allStatuses'), value: '' },
  ...(['new', 'eval', 'faq', 'dismissed'] as const).map((s) => ({
    label: t(`answerFeedback.review.status.${s}`), value: s,
  })),
])
const agentFilterOptions = computed(() => [
  { label: t('answerFeedback.review.allAgents'), value: '' },
  ...agents.value.map((a) => ({ label: a.name, value: a.id })),
])
const setOptions = computed(() => sets.value.map((s) => ({ label: s.name, value: s.id })))
const baseOptions = computed(() => bases.value.map((b) => ({ label: b.name, value: b.id })))

const columns = computed(() => [
  { colKey: 'updated_at', title: t('answerFeedback.review.columns.date') },
  { colKey: 'rating', title: t('answerFeedback.review.columns.rating') },
  { colKey: 'question', title: t('answerFeedback.review.columns.question') },
  { colKey: 'comment', title: t('answerFeedback.review.columns.comment') },
  { colKey: 'agent', title: t('answerFeedback.review.columns.agent') },
  { colKey: 'status', title: t('answerFeedback.review.columns.status') },
])
const pagination = computed(() => ({ current: page.value, pageSize: PAGE_SIZE, total: total.value }))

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
    MessagePlugin.error(t('answerFeedback.review.loadFailed', { message: error?.message || '' }))
  } finally {
    loading.value = false
  }
}

const reload = () => {
  page.value = 1
  void load()
}

const onPage = (info: { current: number }) => {
  page.value = info.current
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

// Detail drawer of one feedback.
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
    MessagePlugin.success(t('answerFeedback.review.done'))
  } catch (error: any) {
    MessagePlugin.error(t('answerFeedback.review.actionFailed', { message: error?.message || '' }))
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

<style lang="less" scoped>
.feedback-review {
  width: 100%;
}

.intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 16px;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
}

.intro-icon {
  color: var(--td-brand-color);
  margin-top: 2px;
  flex-shrink: 0;
}

.intro-title {
  margin: 0 0 4px 0;
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.intro-desc {
  margin: 0;
  font-size: var(--app-text-md);
  line-height: 1.6;
  color: var(--td-text-color-secondary);
}

.summary {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}

.summary-card {
  display: flex;
  flex-direction: column;
  min-width: 140px;
  padding: 12px 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
}

.summary-value {
  font-size: var(--app-text-2xl);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.summary-label {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.rating-filter {
  width: 200px;
}

.clip {
  display: inline-block;
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}

.muted {
  color: var(--td-text-color-secondary);
}

.detail {
  display: flex;
  flex-direction: column;
  gap: 6px;

  h4 {
    margin: 12px 0 0;
    font-size: var(--app-text-md);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }
}

.detail-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.review-block {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-size: var(--app-text-md);
  line-height: 1.6;
  color: var(--td-text-color-primary);
}

.hint {
  margin: 0;
  font-size: var(--app-text-sm);
}

.action-row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 8px;

  &.end {
    justify-content: flex-end;
    margin-top: 16px;
  }
}

.action-select {
  flex: 1;
}
</style>
