<template>
  <div class="gs-ui chat-artifacts-panel">
    <div v-if="previewItem" class="artifact-panel-header">
      <Button variant="ghost" size="icon-sm" :title="$t('agent.artifactDrawer.previewBack')" :aria-label="$t('agent.artifactDrawer.previewBack')" @click="closePreview" class="artifact-back"><AppIcon name="chevron-left" :size="18" />
        
      </Button>
      <ArtifactFileIcon class="artifact-panel-header-icon" :file-name="previewItem.file_name" />
      <div class="artifact-panel-header-title" :title="previewItem.file_name">{{ previewItem.file_name }}</div>
      <Button variant="ghost" size="icon-sm" :disabled="isDownloading(previewItem)" :title="$t('agent.artifactDrawer.download')" :aria-label="$t('agent.artifactDrawer.download')" @click="handleDownload(previewItem)" class="artifact-download"><Spinner v-if="isDownloading(previewItem)" /><AppIcon v-else name="download" :size="16" />
        
      </Button>
      <Button variant="ghost" size="icon-sm" :disabled="isDeleting(previewItem)" :title="$t('agent.artifactDrawer.delete')" :aria-label="$t('agent.artifactDrawer.delete')" @click="handleDelete(previewItem)" class="artifact-download artifact-delete"><Spinner v-if="isDeleting(previewItem)" /><AppIcon v-else name="delete" :size="16" />
        
      </Button>
      <div ref="previewActions" class="artifact-preview-actions" />
    </div>

    <div v-if="previewItem" class="artifact-preview-body">
      <DocumentPreview
        :toolbar-target="previewActions"
        :session-id="sessionId"
        :message-id="previewItem.messageId"
        :artifact-index="previewItem.index"
        :file-type="previewFileType"
        :file-name="previewItem.file_name"
        :active="active"
        fill-height
      />
    </div>

    <div v-else-if="collecting && !items.length" class="artifact-panel-empty">
      <Spinner />
      <span>{{ $t('agent.artifactDrawer.collecting') }}</span>
    </div>
    <div v-else-if="!items.length" class="artifact-panel-empty">
      <AppIcon name="folder-open" :size="32" />
      <span>{{ $t('chat.sandbox.artifactsEmpty') }}</span>
    </div>
    <template v-else>
      <div class="artifact-filters">
        <div class="artifact-scope" role="group" :aria-label="$t('chat.sandbox.artifactScope')">
          <button
            v-if="focusedMessageId"
            type="button"
            :aria-pressed="scope === 'current'"
            @click="scope = 'current'"
          >
            {{ $t('chat.sandbox.artifactsCurrent') }}
            <span>{{ currentItems.length }}</span>
          </button>
          <button type="button" :aria-pressed="scope === 'all'" @click="scope = 'all'">
            {{ $t('chat.sandbox.artifactsAll') }}
            <span>{{ items.length }}</span>
          </button>
        </div>
        <GsSearchInput v-model="searchQuery" class="artifact-search" :placeholder="$t('chat.sandbox.artifactsSearch')"
          :aria-label="$t('chat.sandbox.artifactsSearch')" />
      </div>
      <div v-if="collecting" class="artifact-panel-banner">
        <AppIcon name="loading" class="artifact-panel-banner-spin" />
        <span>{{ $t('agent.artifactDrawer.collecting') }}</span>
      </div>
      <div v-if="!visibleItems.length" class="artifact-panel-empty">
        <AppIcon name="search" :size="24" />
        <span>{{ $t('chat.sandbox.artifactsNoMatches') }}</span>
      </div>
      <ul v-show="visibleItems.length" ref="listRef" class="artifact-list">
        <li
          v-for="item in visibleItems"
          :key="`${item.messageId}:${item.index}-${item.file_name}`"
          class="artifact-item is-previewable"
          :data-message-id="item.messageId"
          :data-artifact-index="item.index"
          @click="openPreview(item)"
        >
          <button type="button" class="artifact-open" :title="$t('agent.artifactDrawer.preview')">
            <ArtifactFileIcon :file-name="item.file_name" />
            <span class="artifact-body">
              <span class="artifact-name" :title="item.file_name">{{ item.file_name }}</span>
              <span class="artifact-meta">
                <span>{{ formatArtifactSize(item.file_size) }}</span>
                <span class="artifact-meta-sep">·</span>
                <span>{{ formatArtifactDateTime(item.created_at) }}</span>
              </span>
            </span>
          </button>
          <Button variant="ghost" size="icon-sm" :disabled="isDownloading(item)" :title="$t('agent.artifactDrawer.download')" :aria-label="$t('agent.artifactDrawer.download')" @click.stop="handleDownload(item)" class="artifact-download"><Spinner v-if="isDownloading(item)" /><AppIcon v-else name="download" :size="16" />
            
          </Button>
          <Button variant="ghost" size="icon-sm" :disabled="isDeleting(item)" :title="$t('agent.artifactDrawer.delete')" :aria-label="$t('agent.artifactDrawer.delete')" @click.stop="handleDelete(item)" class="artifact-download artifact-delete"><Spinner v-if="isDeleting(item)" /><AppIcon v-else name="delete" :size="16" />
            
          </Button>
        </li>
      </ul>
    </template>
  </div>
</template>

<script setup lang="ts">
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { deleteMessageArtifact, downloadArtifact } from '@/api/chat'
import { resolveFilePreviewExt } from '@/utils/filePreview'
import {
  formatArtifactDateTime,
  formatArtifactSize,
  type SessionArtifactItem,
} from '@/utils/sessionArtifacts'
import { useChatSandboxPanel, type ArtifactPanelFocusState } from '@/composables/useChatSandboxPanel'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import DocumentPreview from '@/components/document-preview.vue'
import ArtifactFileIcon from './ArtifactFileIcon.vue'

const props = withDefaults(
  defineProps<{
    sessionId: string
    items: SessionArtifactItem[]
    collecting?: boolean
    active?: boolean
  }>(),
  {
    collecting: false,
    active: true,
  },
)

// The list is a computed over the loaded history, so the panel reports the
// delete upward instead of mutating its own prop.
const emit = defineEmits<{ (e: 'deleted', payload: { messageId: string; index: number }): void }>()

const { t } = useI18n()
const panel = useChatSandboxPanel()
const confirmDelete = useConfirmDelete()
const previewActions = ref<HTMLElement | null>(null)
const listRef = ref<HTMLElement | null>(null)
const previewItem = ref<SessionArtifactItem | null>(null)
const downloading = reactive<Record<string, boolean>>({})
const deleting = reactive<Record<string, boolean>>({})
const focusedMessageId = ref<string | null>(null)
const scope = ref<'current' | 'all'>('all')
const searchQuery = ref('')
const currentItems = computed(() => props.items.filter((item) => item.messageId === focusedMessageId.value))
const visibleItems = computed(() => {
  const items = scope.value === 'current' ? currentItems.value : props.items
  const query = searchQuery.value.trim().toLocaleLowerCase()
  return query ? items.filter((item) => item.file_name.toLocaleLowerCase().includes(query)) : items
})

const previewFileType = computed(() => {
  const item = previewItem.value
  if (!item) return ''
  return resolveFilePreviewExt(item.file_name, item.file_type)
})

function downloadKey(item: SessionArtifactItem): string {
  return `${item.messageId}:${item.index}`
}

function isDownloading(item: SessionArtifactItem): boolean {
  return !!downloading[downloadKey(item)]
}

function isDeleting(item: SessionArtifactItem): boolean {
  return !!deleting[downloadKey(item)]
}

// Each row here is one regeneration of a file, so the delete takes just that
// version. The artifact library, which folds versions into one entry, is where
// deleting the whole file lives.
function handleDelete(item: SessionArtifactItem) {
  if (isDeleting(item)) return
  confirmDelete({
    title: t('agent.artifactDrawer.deleteTitle'),
    body: t('agent.artifactDrawer.deleteConfirm', { name: item.file_name }),
    onConfirm: () => performDelete(item),
  })
}

async function performDelete(item: SessionArtifactItem) {
  if (!props.sessionId || !item.messageId) {
    toast.error(t('agent.artifactDrawer.deleteFailed'))
    return
  }
  const key = downloadKey(item)
  deleting[key] = true
  try {
    await deleteMessageArtifact(props.sessionId, item.messageId, item.index)
    if (previewItem.value && downloadKey(previewItem.value) === key) previewItem.value = null
    emit('deleted', { messageId: item.messageId, index: item.index })
    toast.success(t('agent.artifactDrawer.deleted'))
  } catch (err) {
    console.error('[ChatArtifactsPanel] delete failed:', err)
    toast.error(t('agent.artifactDrawer.deleteFailed'))
  } finally {
    deleting[key] = false
  }
}

function findItem(messageId: string, previewIndex?: number | null): SessionArtifactItem | undefined {
  if (previewIndex != null && Number.isInteger(previewIndex)) {
    return props.items.find((item) => item.messageId === messageId && item.index === previewIndex)
  }
  return props.items.find((item) => item.messageId === messageId)
}

function applyFocus(focus: ArtifactPanelFocusState | null | undefined) {
  if (!focus?.messageId) return
  focusedMessageId.value = focus.messageId
  const wantsPreview = focus.previewIndex != null && Number.isInteger(focus.previewIndex)
  if (wantsPreview) {
    const target = findItem(focus.messageId, focus.previewIndex)
    if (target) previewItem.value = target
    return
  }
  previewItem.value = null
  void nextTick(() => {
    const container = listRef.value
    if (!container) return
    const rows = container.querySelectorAll<HTMLElement>('[data-message-id]')
    for (const row of rows) {
      if (row.getAttribute('data-message-id') === focus.messageId) {
        // Keep positioning inside the list: scrollIntoView can also scroll the
        // outer page horizontally while the fixed panel is sliding into view.
        const itemRect = row.getBoundingClientRect()
        const containerRect = container.getBoundingClientRect()
        let nextTop: number | null = null
        if (itemRect.top < containerRect.top) {
          nextTop = container.scrollTop + itemRect.top - containerRect.top
        } else if (itemRect.bottom > containerRect.bottom) {
          nextTop = container.scrollTop + itemRect.bottom - containerRect.bottom
        }
        if (nextTop !== null) {
          container.scrollTo({ top: Math.max(0, nextTop), behavior: 'instant' })
        }
        break
      }
    }
  })
}

watch(
  () => panel?.artifactFocus.value,
  (focus) => {
    scope.value = focus?.messageId ? 'current' : 'all'
    searchQuery.value = ''
    applyFocus(focus)
  },
  { immediate: true },
)

watch(
  () => props.sessionId,
  () => {
    previewItem.value = null
    focusedMessageId.value = null
    scope.value = 'all'
    searchQuery.value = ''
    panel?.clearArtifactFocus()
  },
)

watch(
  () => props.items,
  (items) => {
    const current = previewItem.value
    if (current) {
      const next = items.find(
        (item) => item.messageId === current.messageId && item.index === current.index,
      )
      if (!next) previewItem.value = null
      return
    }
    if (scope.value === 'current' && !searchQuery.value.trim()) {
      applyFocus(panel?.artifactFocus.value)
    }
  },
)

function openPreview(item: SessionArtifactItem) {
  previewItem.value = item
}

function closePreview() {
  previewItem.value = null
}

async function handleDownload(item: SessionArtifactItem) {
  if (!props.sessionId || !item.messageId) {
    toast.error(t('agent.artifactDrawer.downloadFailed'))
    return
  }
  const key = downloadKey(item)
  downloading[key] = true
  try {
    const blob = await downloadArtifact(props.sessionId, item.messageId, item.index)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = item.file_name || 'artifact'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) {
    console.error('[ChatArtifactsPanel] download failed:', err)
    toast.error(t('agent.artifactDrawer.downloadFailed'))
  } finally {
    downloading[key] = false
  }
}
</script>

<style scoped lang="less">
@import '@/components/css/artifact-filter-tabs.less';

.chat-artifacts-panel {
  flex: 1;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.artifact-panel-header {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  padding: 8px 12px;
  border-bottom: 1px solid var(--td-component-stroke);
  flex-shrink: 0;
}

.artifact-back {
  flex-shrink: 0;
  color: var(--td-text-color-secondary);

}

.artifact-preview-actions {
  flex-shrink: 0;
}

.artifact-panel-header-icon {
  width: 26px;
  height: 32px;
}

.artifact-panel-header-title {
  min-width: 0;
  flex: 1;
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 1.4;
  color: var(--td-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.artifact-preview-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 8px;
}

.artifact-panel-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 32px 16px;
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-md);
  text-align: center;
}

.artifact-panel-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
  border-bottom: 1px solid var(--td-component-stroke);
}

.artifact-panel-banner-spin {
  animation: wk-spin 0.8s linear infinite;
}

.artifact-list {
  margin: 0;
  padding: 0 4px 12px;
  list-style: none;
  overflow: auto;
  flex: 1;
  min-height: 0;
}

.artifact-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 8px;
  border-radius: var(--app-radius-md);

  &.is-previewable {
    cursor: pointer;
  }

  &:hover {
    background: var(--td-bg-color-container-hover);
  }

}

.artifact-filters {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px 12px 12px;
}

.artifact-scope {
  .artifact-filter-tabs();
  align-self: flex-start;

  button {
    display: inline-flex;
    align-items: center;
    gap: 8px;

    span {
      color: inherit;
      opacity: 0.7;
      font-size: var(--app-text-sm);
      font-variant-numeric: tabular-nums;
    }
  }
}

.artifact-search {
  border-radius: 7px;
}

.artifact-body {
  flex: 1;
  min-width: 0;
}

.artifact-open {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0;
  border: 0;
  border-radius: var(--app-radius-xs);
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;

  &:focus-visible {
    outline: 2px solid var(--td-text-color-secondary);
    outline-offset: 4px;
  }
}

.artifact-name {
  display: block;
  font-size: var(--app-text-md);
  font-weight: 500;
  letter-spacing: 0.01em;
  line-height: 1.35;
  color: var(--td-text-color-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.artifact-meta {
  margin-top: 2px;
  font-size: var(--app-text-sm);
  line-height: 1.3;
  color: var(--td-text-color-placeholder);
  display: flex;
  align-items: center;
  gap: 4px;
}

.artifact-meta-sep {
  opacity: 0.6;
}

.artifact-download {
  flex-shrink: 0;
  width: 30px;
  height: 30px;
  border-radius: 7px;
  color: var(--td-text-color-secondary);
  transition: background-color var(--app-motion-fast) ease, color var(--app-motion-fast) ease;

  &:not(:disabled):hover {
    background: color-mix(in srgb, var(--td-text-color-primary) 10%, var(--td-bg-color-container));
    color: var(--td-text-color-primary);
  }

  &:not(:disabled):active {
    background: color-mix(in srgb, var(--td-text-color-primary) 16%, var(--td-bg-color-container));
  }

  &:focus-visible {
    outline: 2px solid var(--td-text-color-secondary);
    outline-offset: 2px;
  }

  &.artifact-delete:not(:disabled):hover {
    background: var(--td-error-color-1);
    color: var(--td-error-color);
  }

}
</style>
