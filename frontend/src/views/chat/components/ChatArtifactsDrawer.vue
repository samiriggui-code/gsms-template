<template>
    <!--
        ChatArtifactsDrawer — right-side drawer that lists every skill-generated
        file attached to the surrounding assistant message, and opens an inline
        preview that reuses DocumentPreview (same renderer as knowledge files
        and chat attachments).

        Usage (from botmsg.vue / AgentStreamDisplay.vue):
            <ChatArtifactsDrawer
                v-model:visible="showArtifacts"
                :session-id="sessionId"
                :message-id="messageId"
                :artifacts="artifacts"
            />
    -->
    <teleport to="body">
        <div
            v-if="previewResizing"
            class="artifact-preview-resize-overlay"
            aria-hidden="true"
        />
        <div
            v-if="internalVisible && previewItem"
            class="artifact-preview-resize-handle"
            :class="{ 'artifact-preview-resize-handle--active': previewResizing }"
            :style="{ right: drawerSize }"
            role="separator"
            aria-orientation="vertical"
            @mousedown.prevent="onPreviewResizeStart"
        >
            <div class="artifact-preview-resize-line" />
        </div>
    </teleport>

    <Sheet :open="internalVisible" @update:open="(open: boolean) => { if (!open) handleClose() }">
    <SheetContent
        side="right"
        class="gs-ui chat-artifacts-drawer max-w-[100vw] gap-0 p-0 sm:max-w-[100vw]"
        :class="{ 'chat-artifacts-drawer--preview': !!previewItem, 'chat-artifacts-drawer--resizing': previewResizing }"
        :style="{ width: drawerSize }"
        @escape-key-down="onDismissAttempt"
        @interact-outside="onDismissAttempt"
    >
        <SheetHeader class="chat-artifacts-drawer__header">
            <SheetTitle class="sr-only">{{ previewItem ? previewItem.file_name : $t('agent.artifactDrawer.title') }}</SheetTitle>
            <SheetDescription class="sr-only">{{ $t('agent.artifactDrawer.title') }}</SheetDescription>
            <div v-if="previewItem" class="artifact-drawer-header artifact-drawer-header--preview">
                <Button variant="ghost" size="icon-sm" :title="$t('agent.artifactDrawer.previewBack')" :aria-label="$t('agent.artifactDrawer.previewBack')" @click="closePreview" class="shrink-0 text-muted-foreground"><AppIcon name="chevron-left" :size="18" />
                    
                </Button>
                <div class="artifact-drawer-header-icon">
                    <AppIcon :name="getFileIcon(previewItem.file_name)" />
                </div>
                <div class="artifact-drawer-header-title" :title="previewItem.file_name">{{ previewItem.file_name }}</div>
                <Button variant="ghost" size="icon-sm" :disabled="!!downloading[previewItem.index]" :title="$t('agent.artifactDrawer.download')" :aria-label="$t('agent.artifactDrawer.download')" @click="handleDownload(previewItem)" class="shrink-0 text-muted-foreground"><Spinner v-if="!!downloading[previewItem.index]" /><AppIcon v-else name="download" :size="16" />
                    
                </Button>
                <div ref="previewActions" class="artifact-preview-actions" />
            </div>
            <div v-else class="artifact-drawer-header">
                <div class="artifact-drawer-header-icon">
                    <AppIcon name="folder" />
                </div>
                <div class="artifact-drawer-header-title">{{ $t('agent.artifactDrawer.title') }}</div>
            </div>
        </SheetHeader>
        <div class="chat-artifacts-drawer__body">
        <div v-if="previewItem" class="artifact-preview-body">
            <DocumentPreview
                :toolbar-target="previewActions"
                :session-id="sessionId"
                :message-id="messageId"
                :artifact-index="previewItem.index"
                :file-type="previewFileType"
                :file-name="previewItem.file_name"
                :active="internalVisible"
                fill-height
            />
        </div>
        <div v-else-if="loading" class="artifact-drawer-empty">
            <Spinner />
            <span>{{ $t('common.loading') }}</span>
        </div>
        <div v-else-if="!items.length" class="artifact-drawer-empty">
            <AppIcon name="folder-open" :size="32" />
            <span>{{ $t('agent.artifactDrawer.empty') }}</span>
        </div>
        <ul v-else class="artifact-list">
            <li
                v-for="item in items"
                :key="`${item.index}-${item.file_name}`"
                class="artifact-item is-previewable"
                @click="openPreview(item)"
            >
                <span class="artifact-icon">
                    <AppIcon :name="getFileIcon(item.file_name)" />
                </span>
                <div class="artifact-body">
                    <div class="artifact-name" :title="item.file_name">{{ item.file_name }}</div>
                    <div class="artifact-meta">
                        <span>{{ formatFileSize(item.file_size) }}</span>
                        <span class="artifact-meta-sep">·</span>
                        <span>{{ formatDateTime(item.created_at) }}</span>
                    </div>
                </div>
                <Button variant="ghost" size="icon-sm" :title="$t('agent.artifactDrawer.preview')" :aria-label="$t('agent.artifactDrawer.preview')" @click.stop="openPreview(item)" class="shrink-0 text-muted-foreground"><AppIcon name="browse" :size="16" />
                    
                </Button>
                <Button variant="ghost" size="icon-sm" :disabled="!!downloading[item.index]" :title="$t('agent.artifactDrawer.download')" :aria-label="$t('agent.artifactDrawer.download')" @click.stop="handleDownload(item)" class="shrink-0 text-muted-foreground"><Spinner v-if="!!downloading[item.index]" /><AppIcon v-else name="download" :size="16" />
                    
                </Button>
            </li>
        </ul>
        </div>
    </SheetContent>
    </Sheet>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { toast } from 'vue-sonner'
/*
 * Design notes:
 *   - The drawer is stateless w.r.t. the download itself; it delegates to
 *     the chat API's downloadArtifact() helper which uses the axios blob
 *     transport (getDown) so the Bearer token stays attached — plain
 *     <a href> would drop it and hit 401.
 *   - Preview reuses DocumentPreview so HTML charts, CSV tables, PDFs,
 *     images, office docs, audio/video, mermaid, and unlabeled text all
 *     go through the same renderer as knowledge-file / attachment preview.
 *   - `items` prefers the props-provided list (already in memory from the
 *     stream payload). When empty, we pull from /artifacts on open so a
 *     refreshed page still shows something without waiting for the parent
 *     to re-hydrate.
 *   - Errors during download are surfaced via toast.error but do
 *     NOT close the drawer, matching spec §7: "抽屉保持打开以便重试其他文件".
 *   - Overlay / Esc while a file is previewed pop back to the list (same as
 *     the header chevron). TDesign still emits update:visible=false after
 *     @close, so we swallow that one emit; the header X still closes all.
 */
import { computed, onMounted, onUnmounted, ref, watch, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { downloadArtifact, listMessageArtifacts, type ArtifactMeta } from '@/api/chat'
import { getFileIcon } from '@/utils/files'
import { resolveFilePreviewExt } from '@/utils/filePreview'
import DocumentPreview from '@/components/document-preview.vue'

const LIST_WIDTH = 440
const PREVIEW_WIDTH_KEY = 'weknora-chat-artifact-preview-width'
const PREVIEW_DEFAULT_WIDTH = 760
const PREVIEW_MIN_WIDTH = 520

const props = defineProps<{
    visible: boolean
    sessionId: string
    messageId: string
    artifacts?: ArtifactMeta[]
    /**
     * Open straight into this artifact's preview instead of the list. Set when
     * the drawer is opened by clicking an inline artifact card in the answer,
     * where the user already picked the file.
     */
    previewIndex?: number | null
}>()

const emit = defineEmits<{
    (e: 'update:visible', v: boolean): void
}>()

const { t } = useI18n()
const previewActions = ref<HTMLElement | null>(null)

/** TDesign always follows @close with update:visible=false; swallow that when popping preview. */
let suppressDrawerClose = false

const internalVisible = computed({
    get: () => props.visible,
    set: (v: boolean) => {
        if (!v && suppressDrawerClose) {
            suppressDrawerClose = false
            return
        }
        emit('update:visible', v)
    },
})

const loading = ref(false)
const fetched = ref<ArtifactMeta[]>([])
const downloading = reactive<Record<number, boolean>>({})
const previewItem = ref<ArtifactMeta | null>(null)
// Opening the drawer from an inline artifact card jumps straight to the
// preview, so there is no list behind it to pop back to — overlay/Esc should
// dismiss the whole drawer. Coming from the list, they pop back to it.
const previewOpenedDirectly = ref(false)
const previewWidth = ref(PREVIEW_DEFAULT_WIDTH)
const previewResizing = ref(false)

let previewResizeStartX = 0
let previewResizeStartWidth = 0

const items = computed<ArtifactMeta[]>(() => {
    if (props.artifacts && props.artifacts.length) return props.artifacts
    return fetched.value
})

const previewFileType = computed(() => {
    const item = previewItem.value
    if (!item) return ''
    return resolveFilePreviewExt(item.file_name, item.file_type)
})

const drawerSize = computed(() => (
    `min(${previewItem.value ? previewWidth.value : LIST_WIDTH}px, 100%)`
))

function previewMaxWidth() {
    return Math.min(1600, Math.max(PREVIEW_MIN_WIDTH, Math.floor(window.innerWidth * 0.95)))
}

function clampPreviewWidth(width: number) {
    return Math.max(PREVIEW_MIN_WIDTH, Math.min(previewMaxWidth(), width))
}

function loadPreviewWidth() {
    try {
        const raw = localStorage.getItem(PREVIEW_WIDTH_KEY)
        const parsed = raw ? parseInt(raw, 10) : NaN
        if (!Number.isNaN(parsed)) {
            previewWidth.value = clampPreviewWidth(parsed)
        }
    } catch {
        /* ignore */
    }
}

function onPreviewResizeStart(e: MouseEvent) {
    previewResizing.value = true
    previewResizeStartX = e.clientX
    previewResizeStartWidth = previewWidth.value
    document.addEventListener('mousemove', onPreviewResizeMove)
    document.addEventListener('mouseup', onPreviewResizeEnd)
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
}

function onPreviewResizeMove(e: MouseEvent) {
    const delta = previewResizeStartX - e.clientX
    previewWidth.value = clampPreviewWidth(previewResizeStartWidth + delta)
}

function onPreviewResizeEnd() {
    document.removeEventListener('mousemove', onPreviewResizeMove)
    document.removeEventListener('mouseup', onPreviewResizeEnd)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    previewResizing.value = false
    try {
        localStorage.setItem(PREVIEW_WIDTH_KEY, String(previewWidth.value))
    } catch {
        /* ignore */
    }
}

function cleanupPreviewResize() {
    document.removeEventListener('mousemove', onPreviewResizeMove)
    document.removeEventListener('mouseup', onPreviewResizeEnd)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    previewResizing.value = false
}

function onWindowResize() {
    previewWidth.value = clampPreviewWidth(previewWidth.value)
}

watch(
    () => props.visible,
    async (open) => {
        if (!open) {
            suppressDrawerClose = false
            previewItem.value = null
            previewOpenedDirectly.value = false
            return
        }
        if (props.artifacts && props.artifacts.length) {
            fetched.value = []
            applyRequestedPreview()
            return
        }
        if (!props.sessionId || !props.messageId) return
        loading.value = true
        try {
            const res: any = await listMessageArtifacts(props.sessionId, props.messageId)
            const data = (res && (res.data || res)) as ArtifactMeta[] | undefined
            fetched.value = Array.isArray(data) ? data : []
            applyRequestedPreview()
        } catch (err) {
            console.error('[ChatArtifactsDrawer] load failed:', err)
            fetched.value = []
        } finally {
            loading.value = false
        }
    },
)

// Clicking a second inline card while the drawer is already open should swap
// the preview rather than leave the previous file on screen.
watch(() => props.previewIndex, () => {
    if (props.visible) applyRequestedPreview()
})

function applyRequestedPreview() {
    if (!Number.isInteger(props.previewIndex as number)) return
    const target = items.value.find((item) => item.index === props.previewIndex)
    if (!target) return
    previewItem.value = target
    previewOpenedDirectly.value = true
}

/**
 * Échap ou clic hors du tiroir : depuis la liste, un aperçu revient à la liste au lieu de tout fermer.
 * Un clic sur la poignée de largeur (hors du tiroir) ne ferme rien.
 */
function onDismissAttempt(e: Event) {
    const target = (e as CustomEvent<{ originalEvent?: Event }>).detail?.originalEvent?.target ?? e.target
    if (target instanceof Element && target.closest('.artifact-preview-resize-handle, .artifact-preview-resize-overlay')) {
        e.preventDefault()
        return
    }
    if (previewItem.value && !previewOpenedDirectly.value) {
        e.preventDefault()
        closePreview()
    }
}

function handleClose(context?: { trigger?: string }) {
    const dismissedFromOutside = context?.trigger === 'overlay' || context?.trigger === 'esc'
    const popPreview = !!previewItem.value && !previewOpenedDirectly.value && dismissedFromOutside
    if (popPreview) {
        closePreview()
        suppressDrawerClose = true
        return
    }
    previewItem.value = null
    previewOpenedDirectly.value = false
    emit('update:visible', false)
}

function openPreview(item: ArtifactMeta) {
    previewItem.value = item
    previewOpenedDirectly.value = false
}

function closePreview() {
    previewItem.value = null
    previewOpenedDirectly.value = false
}

function formatFileSize(size: number): string {
    if (!size || size < 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB']
    let s = size
    let unit = 0
    while (s >= 1024 && unit < units.length - 1) {
        s /= 1024
        unit++
    }
    return unit === 0 ? `${s} ${units[unit]}` : `${s.toFixed(1)} ${units[unit]}`
}

function formatDateTime(raw: string): string {
    if (!raw) return '—'
    const d = new Date(raw)
    if (Number.isNaN(d.getTime())) return raw
    const pad = (n: number) => String(n).padStart(2, '0')
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function handleDownload(item: ArtifactMeta) {
    if (!props.sessionId || !props.messageId) {
        toast.error(t('agent.artifactDrawer.downloadFailed'))
        return
    }
    downloading[item.index] = true
    try {
        const blob = await downloadArtifact(props.sessionId, props.messageId, item.index)
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = item.file_name || 'artifact'
        document.body.appendChild(a)
        a.click()
        document.body.removeChild(a)
        setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (err) {
        console.error('[ChatArtifactsDrawer] download failed:', err)
        toast.error(t('agent.artifactDrawer.downloadFailed'))
    } finally {
        downloading[item.index] = false
    }
}

onMounted(() => {
    loadPreviewWidth()
    window.addEventListener('resize', onWindowResize)
})

onUnmounted(() => {
    window.removeEventListener('resize', onWindowResize)
    cleanupPreviewResize()
})
</script>

<style lang="less" scoped>
.artifact-drawer-header {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    width: 100%;
    padding-right: 32px;
}

.artifact-drawer-header--preview {
    padding-right: 32px;
}

.artifact-preview-actions {
    flex-shrink: 0;
}

.artifact-drawer-header-icon {
    flex-shrink: 0;
    width: 24px;
    height: 24px;
    border-radius: var(--app-radius-sm);
    display: flex;
    align-items: center;
    justify-content: center;
    background: color-mix(in srgb, var(--td-brand-color) 10%, transparent);
    color: var(--td-brand-color);
    font-size: var(--app-text-lg);
}

.artifact-drawer-header-title {
    min-width: 0;
    flex: 1;
    font-size: var(--app-text-base);
    font-weight: 500;
    line-height: 20px;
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
    height: 100%;
}

.artifact-drawer-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 48px 16px;
    color: var(--td-text-color-placeholder);
    font-size: var(--app-text-md);
}

.artifact-list {
    margin: 0;
    padding: 0;
    list-style: none;
}

.artifact-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 4px;
    border-bottom: 1px solid var(--td-component-stroke);
    border-radius: var(--app-radius-md);

    &:last-child {
        border-bottom: none;
    }

    &.is-previewable {
        cursor: pointer;
    }

    &:hover {
        background: var(--td-bg-color-container-hover);
    }

    &:hover .artifact-icon {
        color: var(--td-brand-color);
    }
}

.artifact-icon {
    flex-shrink: 0;
    width: 28px;
    height: 28px;
    border-radius: var(--app-radius-sm);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: var(--app-text-xl);
    background: var(--td-bg-color-secondarycontainer);
    color: var(--td-text-color-secondary);
    transition: color var(--app-motion-fast) ease;
}

.artifact-body {
    flex: 1;
    min-width: 0;
}

.artifact-name {
    font-size: var(--app-text-base);
    font-weight: 600;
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

.artifact-preview-resize-overlay {
    position: fixed;
    inset: 0;
    z-index: 3001;
    cursor: col-resize;
}

.artifact-preview-resize-handle {
    position: fixed;
    top: 0;
    bottom: 0;
    width: 12px;
    margin-left: -6px;
    // This drawer belongs to the conversation and overlays the assistant too.
    z-index: 3002;
    cursor: col-resize;
    display: flex;
    align-items: center;
    justify-content: center;
}

.artifact-preview-resize-line {
    width: 2px;
    height: 48px;
    border-radius: 1px;
    background: var(--td-component-border);
    opacity: 0.55;
    transition: opacity var(--app-motion-fast) ease, background var(--app-motion-fast) ease;
}

.artifact-preview-resize-handle:hover .artifact-preview-resize-line,
.artifact-preview-resize-handle--active .artifact-preview-resize-line {
    opacity: 1;
    background: var(--td-brand-color);
}
</style>

<style lang="less">
/* Tiroir téléporté dans body : styles globaux. */
.chat-artifacts-drawer {
    .chat-artifacts-drawer__header {
        flex-direction: row;
        align-items: center;
        height: var(--app-chat-header-height);
        min-height: var(--app-chat-header-height);
        padding: 0 12px;
        border-bottom: 1px solid var(--td-component-stroke);
        flex-shrink: 0;
        gap: 0;
    }

    > button:last-child {
        top: calc((var(--app-chat-header-height) - 16px) / 2);
        right: 14px;
    }

    .chat-artifacts-drawer__body {
        flex: 1;
        min-height: 0;
        overflow-y: auto;
        padding: 4px 20px 16px;
    }
}

.chat-artifacts-drawer--preview .chat-artifacts-drawer__body {
    padding: 12px 16px 16px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
}

.chat-artifacts-drawer--resizing {
    transition: none !important;

    .artifact-preview-body,
    .document-preview,
    iframe,
    .pdf-iframe,
    .html-iframe {
        pointer-events: none;
        user-select: none;
    }
}
</style>
