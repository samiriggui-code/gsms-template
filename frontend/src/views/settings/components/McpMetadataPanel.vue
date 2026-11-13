<template>
  <section class="setting-drawer__section mcp-settings-group mcp-metadata">
    <div class="section-title-block">
      <div class="metadata-heading">
        <h4 class="setting-drawer__section-title">{{ t('mcpMetadata.tools') }}</h4>
        <GsTooltip v-if="!busy || snapshot" :content="t('mcpMetadata.cacheHint')" side="top">
          <Button variant="ghost" size="sm" :disabled="(loading || disabled || policyBusy) || (refreshing)" @click="refresh" class="text-primary hover:text-primary"><Spinner v-if="refreshing" /><AppIcon v-else name="refresh" />
            
            {{ t(snapshot ? 'mcpMetadata.refresh' : 'mcpMetadata.fetch') }}
          </Button>
        </GsTooltip>
      </div>
      <p v-if="snapshot" class="snapshot-meta">
        <AssistantActionButton v-if="snapshot.tools.length" :label="t('assistant.actions.toolExamples')"
          :query="t('assistant.prompts.explainMcpTools', { id: serviceId })" :disabled="busy || refreshing" />
        <span class="snapshot-meta__item">{{ t('mcpMetadata.toolCount', { count: snapshot.tools.length }) }}</span>
        <span v-if="snapshot.server_name" class="snapshot-meta__item">{{ snapshot.server_name }} {{ snapshot.server_version }}</span>
        <span class="snapshot-meta__item">{{ t('mcpMetadata.syncedAt') }}{{ formatTime(snapshot.synced_at) }}</span>
        <GsTooltip v-if="!hasServerDocumentation" :content="t('mcpMetadata.noServerDocumentation')" side="top">
          <button type="button" class="snapshot-meta__help" :aria-label="t('mcpMetadata.noServerDocumentation')">
            <AppIcon name="help-circle" :size="16" />
          </button>
        </GsTooltip>
        <Popover v-else v-model:open="docsOpen">
<PopoverTrigger as-child><button
            type="button"
            class="snapshot-meta__docs"
            :aria-expanded="docsOpen"
            :aria-label="t('mcpMetadata.serverDocumentation')"
          >
            <span>{{ t('mcpMetadata.serverDocumentation') }}</span>
            <AppIcon name="chevron-down" :size="14" />
          </button></PopoverTrigger>
<PopoverContent align="start" class="gs-ui w-[400px] max-w-[calc(100vw-24px)] overflow-hidden p-0 mcp-server-docs-popup-overlay">
            <div class="server-docs-popup" @click.stop>
              <div class="server-docs-popup__title">{{ t('mcpMetadata.serverDocumentation') }}</div>
              <p v-if="snapshot.server_description">{{ snapshot.server_description }}</p>
              <pre v-if="snapshot.instructions">{{ snapshot.instructions }}</pre>
            </div>
          </PopoverContent>
</Popover>
      </p>
    </div>
    <div class="relative">
      <div v-if="busy" class="absolute inset-0 z-[1] flex items-center justify-center gap-2 bg-background/60 text-sm text-muted-foreground">
        <Spinner />{{ t('mcpMetadata.fetching') }}
      </div>
      <div class="metadata-body">
        <div v-if="error" class="metadata-error">
          <p class="form-desc form-desc--error">{{ error }}</p>
          <AssistantActionButton :label="t('assistant.actions.diagnose')"
            :query="t('assistant.prompts.mcpFailure', { id: serviceId })"
            :selection="{ field: t('mcpMetadata.tools'), text: error }"
            :disabled="busy || disabled || policyBusy" />
        </div>
        <p v-else-if="snapshot?.stale" class="form-desc form-desc--warn">{{ t('mcpMetadata.stale') }}</p>
        <p v-else-if="!busy && !snapshot" class="form-desc">{{ t('mcpMetadata.notSynced') }}</p>
        <template v-if="snapshot">
          <McpToolsList :tools="snapshot.tools" :service-id="snapshot.stale ? undefined : serviceId" @busy="onPolicyBusy" />
        </template>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Spinner } from '@/components/ui/spinner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getMCPMetadata, refreshMCPMetadata, type MCPMetadata } from '@/api/mcp-service'
import McpToolsList from './McpToolsList.vue'
import { useAssistantDataChange } from '@/utils/assistantDataChange'
import AssistantActionButton from '@/components/assistant/AssistantActionButton.vue'

const props = defineProps<{ serviceId: string; disabled?: boolean }>()
const emit = defineEmits<{ (e: 'busy', value: boolean): void; (e: 'synced', value: boolean): void }>()
const { t } = useI18n()
const snapshot = ref<MCPMetadata | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const policyBusy = ref(false)
const docsOpen = ref(false)
const error = ref('')
let generation = 0
let assistantRead = 0
const busy = computed(() => loading.value || (refreshing.value && !snapshot.value))
const hasServerDocumentation = computed(() => !!(snapshot.value?.instructions || snapshot.value?.server_description))

function onPolicyBusy(busyPolicy: boolean) {
  policyBusy.value = busyPolicy
  emit('busy', busyPolicy || refreshing.value)
}

function setSnapshot(saved: MCPMetadata | null) {
  snapshot.value = saved
  docsOpen.value = false
  emit('synced', !!(saved && !saved.stale))
}

function errorText(e: any) {
  return e?.response?.data?.error?.message || e?.message || t('mcpMetadata.failed')
}

function formatTime(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

async function refreshFrom(current: number) {
  if (refreshing.value || props.disabled || policyBusy.value) return
  assistantRead++
  refreshing.value = true
  error.value = ''
  emit('busy', true)
  try {
    const saved = await refreshMCPMetadata(props.serviceId)
    if (current === generation) setSnapshot(saved)
  } catch (e) {
    if (current === generation) error.value = errorText(e)
  } finally {
    if (current === generation) {
      refreshing.value = false
      emit('busy', policyBusy.value)
    }
  }
}

watch(() => props.serviceId, async id => {
  const current = ++generation
  const read = ++assistantRead
  setSnapshot(null)
  error.value = ''
  refreshing.value = false
  emit('busy', false)
  if (!id) return
  loading.value = true
  try {
    const saved = await getMCPMetadata(id)
    if (current !== generation || read !== assistantRead) return
    if (!saved && !props.disabled) {
      loading.value = false
      await refreshFrom(current)
      return
    }
    setSnapshot(saved)
  } catch (e) {
    if (current === generation && read === assistantRead) error.value = errorText(e)
  } finally {
    if (current === generation) loading.value = false
  }
}, { immediate: true })

// Assistant synchronization already contacted the upstream. Only read the
// persisted snapshot here so a change event never triggers another refresh.
useAssistantDataChange(() => {
  if (!props.serviceId) return
  const current = generation
  const read = ++assistantRead
  void getMCPMetadata(props.serviceId).then(saved => {
    if (current !== generation || read !== assistantRead || refreshing.value) return
    setSnapshot(saved)
    error.value = ''
  }).catch(e => {
    if (current === generation && read === assistantRead) error.value = errorText(e)
  })
}, { areas: ['mcp_service'] })

function refresh() {
  void refreshFrom(generation)
}

onBeforeUnmount(() => { generation++; emit('busy', false); emit('synced', false) })
</script>

<style scoped lang="less">
.metadata-error {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.metadata-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.metadata-heading h4 {
  margin: 0;
}

.form-desc {
  margin: 4px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.5;
  color: var(--td-text-color-placeholder);

  &--error {
    color: var(--td-error-color);
  }

  &--warn {
    color: var(--td-warning-color);
  }
}

.metadata-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 48px;
}

.metadata-body .form-desc {
  margin: 0;
}

.snapshot-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 0;
  margin: 4px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.4;
  color: var(--td-text-color-placeholder);
}

.snapshot-meta__item + .snapshot-meta__item::before {
  content: '·';
  margin: 0 6px;
}

.snapshot-meta > :not(.snapshot-meta__item) {
  margin-left: 8px;
}

.snapshot-meta__help,
.snapshot-meta__docs {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--td-text-color-placeholder);
  cursor: pointer;
}

.snapshot-meta__docs {
  font: inherit;
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.snapshot-meta__help {
  cursor: help;
}

.snapshot-meta__help:hover,
.snapshot-meta__help:focus-visible,
.snapshot-meta__docs:hover,
.snapshot-meta__docs:focus-visible,
.snapshot-meta__docs[aria-expanded='true'] {
  color: var(--td-brand-color);
}
</style>

<!-- The popover attaches to body; z-index must sit above SettingDrawer (2500). -->
<style lang="less">
.mcp-server-docs-popup-overlay {
  z-index: 3100 !important;


  .server-docs-popup {
    padding: 14px 16px 12px;
    max-height: min(70vh, 420px);
    overflow: auto;
  }

  .server-docs-popup__title {
    font-size: var(--app-text-md);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }

  .server-docs-popup p,
  .server-docs-popup pre {
    margin: 8px 0 0;
    font: inherit;
    font-size: var(--app-text-sm);
    line-height: 1.6;
    color: var(--td-text-color-secondary);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
}

</style>
