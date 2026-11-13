<template>
  <div class="gs-ui guardrails-settings">
    <div class="section-header">
      <h2>{{ t('guardrailsSettings.title') }}</h2>
      <p class="section-description">{{ t('guardrailsSettings.description') }}</p>
    </div>

    <div class="intro">
      <AppIcon name="secured" class="intro-icon" />
      <div>
        <p class="intro-title">{{ t('guardrailsSettings.introTitle') }}</p>
        <p class="intro-desc">{{ t('guardrailsSettings.introDescription') }}</p>
      </div>
    </div>

    <div class="settings-group">
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('guardrailsSettings.modeLabel') }}</label>
          <p class="desc">{{ t(`guardrailsSettings.modes.${draft.mode}.desc`) }}</p>
        </div>
        <div class="setting-control">
          <ToggleGroup type="single" variant="outline" size="sm" :model-value="draft.mode" :disabled="loading" @update:model-value="(v) => { if (v === undefined || v === null || v === '') return; draft.mode = v as any }">
            <ToggleGroupItem :value="mode" v-for="mode in GUARDRAILS_MODES" :key="mode" class="px-3">
              {{ t(`guardrailsSettings.modes.${mode}.label`) }}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
      </div>

      <div v-for="check in CHECKS" :key="check" class="setting-row">
        <div class="setting-info">
          <label>{{ t(`guardrailsSettings.checks.${check}.label`) }}</label>
          <p class="desc">{{ t(`guardrailsSettings.checks.${check}.desc`) }}</p>
        </div>
        <div class="setting-control">
          <Switch v-model="draft[check]" :disabled="loading || draft.mode === 'off'" />
        </div>
      </div>

      <div class="setting-row setting-row--stacked">
        <div class="setting-info">
          <label>{{ t('guardrailsSettings.blockedTermsLabel') }}</label>
          <p class="desc">{{ t('guardrailsSettings.blockedTermsDescription') }}</p>
        </div>
        <Textarea v-model="termsText" rows="3" :placeholder="t('guardrailsSettings.blockedTermsPlaceholder')" :disabled="loading || draft.mode === 'off'" class="max-h-[236px]" />
        <p class="desc hint">
          {{ t('guardrailsSettings.blockedTermsCount', { count: terms.length, max: MAX_GUARDRAILS_BLOCKED_TERMS }) }}
        </p>
      </div>

      <div class="setting-row setting-row--stacked">
        <div class="setting-info">
          <label>{{ t('guardrailsSettings.blockedMessageLabel') }}</label>
          <p class="desc">{{ t('guardrailsSettings.blockedMessageDescription') }}</p>
        </div>
        <Textarea v-model="draft.blocked_message" rows="2" :maxlength="MAX_GUARDRAILS_BLOCKED_MESSAGE_LENGTH" :placeholder="t('guardrailsSettings.blockedMessagePlaceholder')" :disabled="loading || draft.mode === 'off'" class="max-h-[126px]" />
      </div>
    </div>

    <div class="actions">
      <Button :disabled="(loading || !dirty) || (saving)" @click="save"><Spinner v-if="saving" />
        {{ t('guardrailsSettings.save') }}
      </Button>
    </div>

    <h3 class="group-title">{{ t('guardrailsSettings.journalTitle') }}</h3>
    <p class="desc journal-desc">{{ t('guardrailsSettings.journalDescription') }}</p>
    <Alert v-if="journalError" variant="destructive" class="journal-alert"><AlertDescription>{{ journalError }}</AlertDescription></Alert>
    <GsDataTable row-key="id" :data="journal" :columns="columns" :loading="journalLoading" size="small" :empty="t('guardrailsSettings.journalEmpty')">
      <template #created_at="{ row }">{{ formatDate(row.created_at) }}</template>
      <template #outcome="{ row }">
        <Badge :variant="tagVariant(row.outcome === 'denied' ? 'danger' : 'warning')">
          {{ t(row.outcome === 'denied' ? 'guardrailsSettings.outcomes.refused' : 'guardrailsSettings.outcomes.logged') }}
        </Badge>
      </template>
      <template #kinds="{ row }">
        <Badge variant="secondary" v-for="kind in detailsOf(row).kinds || []" :key="kind" class="kind-tag">
          {{ t(`guardrailsSettings.kinds.${kind}`) }}
        </Badge>
      </template>
      <template #channel="{ row }">{{ channelLabel(detailsOf(row).channel) }}</template>
      <template #excerpt="{ row }"><span class="excerpt">{{ detailsOf(row).excerpt }}</span></template>
    </GsDataTable>
    <div v-if="journalHasMore" class="journal-more">
      <Button variant="ghost" :disabled="journalLoading" @click="loadJournal(false)"><Spinner v-if="journalLoading" />
        {{ t('guardrailsSettings.journalMore') }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Alert, AlertDescription } from '@/components/ui/alert'
import GsDataTable from '@/components/gs/GsDataTable.vue'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { tagVariant } from '@/lib/tagVariant'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import {
  GUARDRAILS_AUDIT_ACTION,
  GUARDRAILS_MODES,
  MAX_GUARDRAILS_BLOCKED_MESSAGE_LENGTH,
  MAX_GUARDRAILS_BLOCKED_TERMS,
  defaultGuardrailsConfig,
  getTenantGuardrailsConfig,
  parseBlockedTerms,
  updateTenantGuardrailsConfig,
  type GuardrailsAuditDetails,
  type GuardrailsConfig,
} from '@/api/guardrails'
import { listAuditLog, type AuditLog } from '@/api/tenant/audit-log'

const CHECKS = ['detect_injection', 'mask_personal_data', 'detect_prompt_leak'] as const
const JOURNAL_PAGE_SIZE = 50
const KNOWN_CHANNELS = ['web', 'embed', 'im', 'mcp_endpoint', 'internal',
  'api_tenant_key', 'api_platform_key', 'api_direct_header', 'api_signed_token']

const { t, locale } = useI18n()
const authStore = useAuthStore()

const loading = ref(true)
const saving = ref(false)
const saved = ref<GuardrailsConfig>(defaultGuardrailsConfig())
const draft = reactive<GuardrailsConfig>(defaultGuardrailsConfig())
const termsText = ref('')
const terms = computed(() => parseBlockedTerms(termsText.value))

const syncDraft = (config: GuardrailsConfig) => {
  saved.value = { ...config, blocked_terms: [...(config.blocked_terms || [])] }
  Object.assign(draft, { ...saved.value, blocked_terms: [...saved.value.blocked_terms] })
  termsText.value = saved.value.blocked_terms.join('\n')
}

const nextConfig = (): GuardrailsConfig => ({
  ...draft,
  blocked_terms: terms.value,
  blocked_message: draft.blocked_message.trim(),
})

const dirty = computed(() => JSON.stringify(nextConfig()) !== JSON.stringify(saved.value))

const load = async () => {
  loading.value = true
  try {
    const res = await getTenantGuardrailsConfig()
    syncDraft({ ...defaultGuardrailsConfig(), ...(res?.data || {}) })
  } catch (error: any) {
    toast.error(t('guardrailsSettings.loadFailed', { message: error?.message || '' }))
  } finally {
    loading.value = false
  }
}

const save = async () => {
  const next = nextConfig()
  if (next.blocked_terms.length > MAX_GUARDRAILS_BLOCKED_TERMS) {
    toast.warning(t('guardrailsSettings.tooManyTerms', { max: MAX_GUARDRAILS_BLOCKED_TERMS }))
    return
  }
  saving.value = true
  try {
    const res = await updateTenantGuardrailsConfig(next)
    syncDraft({ ...defaultGuardrailsConfig(), ...(res?.data || next) })
    toast.success(t('guardrailsSettings.saved'))
  } catch (error: any) {
    toast.error(t('guardrailsSettings.saveFailed', { message: error?.message || '' }))
  } finally {
    saving.value = false
  }
}

// Journal: the workspace audit entries of the guardrails checks.
const journal = ref<AuditLog[]>([])
const journalCursor = ref(0)
const journalHasMore = ref(false)
const journalLoading = ref(false)
const journalError = ref('')

const columns = computed(() => [
  { colKey: 'created_at', title: t('guardrailsSettings.columns.date') },
  { colKey: 'outcome', title: t('guardrailsSettings.columns.outcome') },
  { colKey: 'kinds', title: t('guardrailsSettings.columns.kinds') },
  { colKey: 'channel', title: t('guardrailsSettings.columns.channel') },
  { colKey: 'excerpt', title: t('guardrailsSettings.columns.excerpt') },
])

const detailsOf = (row: AuditLog): GuardrailsAuditDetails => {
  if (!row.details) return {}
  if (typeof row.details === 'string') {
    try {
      return JSON.parse(row.details) as GuardrailsAuditDetails
    } catch {
      return {}
    }
  }
  return row.details as GuardrailsAuditDetails
}

const channelLabel = (channel?: string) => {
  if (!channel) return t('guardrailsSettings.channels.unknown')
  return KNOWN_CHANNELS.includes(channel) ? t(`guardrailsSettings.channels.${channel}`) : channel
}

const formatDate = (value: string) => {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString(locale.value)
}

const loadJournal = async (reset: boolean) => {
  const tenantId = authStore.effectiveTenantId
  if (!tenantId || journalLoading.value) return
  journalLoading.value = true
  journalError.value = ''
  try {
    const resp = await listAuditLog(Number(tenantId), {
      action: GUARDRAILS_AUDIT_ACTION,
      limit: JOURNAL_PAGE_SIZE,
      after_id: reset ? undefined : journalCursor.value || undefined,
    })
    const rows = resp.data || []
    journal.value = reset ? rows : [...journal.value, ...rows]
    journalCursor.value = resp.next_cursor || 0
    journalHasMore.value = !!resp.next_cursor && rows.length > 0
  } catch (error: any) {
    journalError.value = t('guardrailsSettings.journalFailed', { message: error?.message || '' })
  } finally {
    journalLoading.value = false
  }
}

watch(() => authStore.effectiveTenantId, () => {
  void load()
  void loadJournal(true)
})

onMounted(() => {
  void load()
  void loadJournal(true)
})
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.guardrails-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 8px;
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

.settings-group {
  display: flex;
  flex-direction: column;
}

.setting-row {
  .setting-row();
}

.setting-row--stacked {
  flex-direction: column;
  align-items: stretch;
  gap: 8px;
}

.setting-info {
  .setting-info();
}

.setting-control {
  .setting-control();
}

.hint {
  margin: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-placeholder);
}

.actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.group-title {
  margin: 32px 0 4px;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.journal-desc {
  margin: 0 0 12px;
  font-size: var(--app-text-md);
  color: var(--td-text-color-secondary);
}

.journal-alert {
  margin-bottom: 12px;
}

.kind-tag {
  margin-right: 4px;
}

.excerpt {
  color: var(--td-text-color-secondary);
  word-break: break-word;
}

.journal-more {
  display: flex;
  justify-content: center;
  margin-top: 8px;
}
</style>
