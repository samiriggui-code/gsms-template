<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import DocumentPreview from '@/components/document-preview.vue'
import { useChatAttachmentPreviewDrawer } from '@/composables/useChatAttachmentPreviewDrawer'

const drawer = useChatAttachmentPreviewDrawer()

const MAIN_DRAWER_WIDTH_KEY = 'weknora-chat-attachment-drawer-width'
const MAIN_DRAWER_DEFAULT_WIDTH = 654
const MAIN_DRAWER_MIN_WIDTH = 480

const mainDrawerWidth = ref(MAIN_DRAWER_DEFAULT_WIDTH)
const mainDrawerResizing = ref(false)

let mainResizeStartX = 0
let mainResizeStartWidth = 0

const visible = computed(() => drawer?.visible.value ?? false)
const target = computed(() => drawer?.target.value ?? null)

function mainDrawerMaxWidth() {
  return Math.min(1600, Math.max(MAIN_DRAWER_MIN_WIDTH, Math.floor(window.innerWidth * 0.95)))
}

function clampMainDrawerWidth(width: number) {
  return Math.max(MAIN_DRAWER_MIN_WIDTH, Math.min(mainDrawerMaxWidth(), width))
}

function loadMainDrawerWidth() {
  try {
    const raw = localStorage.getItem(MAIN_DRAWER_WIDTH_KEY)
    const parsed = raw ? parseInt(raw, 10) : NaN
    if (!Number.isNaN(parsed)) {
      mainDrawerWidth.value = clampMainDrawerWidth(parsed)
    }
  } catch {
    /* ignore */
  }
}

function onMainDrawerResizeStart(e: MouseEvent) {
  mainDrawerResizing.value = true
  mainResizeStartX = e.clientX
  mainResizeStartWidth = mainDrawerWidth.value
  document.addEventListener('mousemove', onMainDrawerResizeMove)
  document.addEventListener('mouseup', onMainDrawerResizeEnd)
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
}

function onMainDrawerResizeMove(e: MouseEvent) {
  const delta = mainResizeStartX - e.clientX
  mainDrawerWidth.value = clampMainDrawerWidth(mainResizeStartWidth + delta)
}

function onMainDrawerResizeEnd() {
  document.removeEventListener('mousemove', onMainDrawerResizeMove)
  document.removeEventListener('mouseup', onMainDrawerResizeEnd)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  mainDrawerResizing.value = false
  try {
    localStorage.setItem(MAIN_DRAWER_WIDTH_KEY, String(mainDrawerWidth.value))
  } catch {
    /* ignore */
  }
}

function cleanupMainDrawerResize() {
  document.removeEventListener('mousemove', onMainDrawerResizeMove)
  document.removeEventListener('mouseup', onMainDrawerResizeEnd)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  mainDrawerResizing.value = false
}

function onWindowResize() {
  mainDrawerWidth.value = clampMainDrawerWidth(mainDrawerWidth.value)
}

/** Un clic sur la poignée de largeur (hors du tiroir) ne le ferme pas. */
function onInteractOutside(e: Event) {
  const target = (e as CustomEvent<{ originalEvent?: Event }>).detail?.originalEvent?.target ?? e.target
  if (target instanceof Element && target.closest('.chat-attachment-drawer-resize-handle, .chat-attachment-drawer-resize-overlay')) {
    e.preventDefault()
  }
}

function close() {
  drawer?.close()
}

onMounted(() => {
  loadMainDrawerWidth()
  window.addEventListener('resize', onWindowResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', onWindowResize)
  cleanupMainDrawerResize()
})
</script>

<template>
  <teleport to="body">
    <div
      v-if="mainDrawerResizing"
      class="chat-attachment-drawer-resize-overlay"
      aria-hidden="true"
    />
    <div
      v-if="visible"
      class="chat-attachment-drawer-resize-handle"
      :class="{ 'chat-attachment-drawer-resize-handle--active': mainDrawerResizing }"
      :style="{ right: `${mainDrawerWidth}px` }"
      role="separator"
      aria-orientation="vertical"
      @mousedown.prevent="onMainDrawerResizeStart"
    >
      <div class="chat-attachment-drawer-resize-line" />
    </div>
  </teleport>

  <Sheet :open="visible" @update:open="(open: boolean) => { if (!open) close() }">
  <SheetContent
    side="right"
    :class="['gs-ui chat-attachment-preview-drawer max-w-[100vw] gap-0 p-0 sm:max-w-[100vw]', { 'chat-attachment-preview-drawer--resizing': mainDrawerResizing }]"
    :style="{ width: `min(${mainDrawerWidth}px, 100vw)` }"
    @interact-outside="onInteractOutside"
  >
    <SheetHeader class="chat-attachment-preview-drawer__header">
      <SheetTitle class="sr-only">{{ target?.fileName || '' }}</SheetTitle>
      <SheetDescription class="sr-only">{{ target?.fileName || '' }}</SheetDescription>
      <div class="chat-attachment-drawer-header">
        <div class="chat-attachment-drawer-header-icon">
          <AppIcon name="file" />
        </div>
        <div class="chat-attachment-drawer-header-text">
          <div class="chat-attachment-drawer-header-title">{{ target?.fileName || '' }}</div>
        </div>
      </div>
    </SheetHeader>

    <section v-if="target" class="chat-attachment-drawer-body chat-attachment-preview-drawer__body">
      <DocumentPreview
        :session-id="target.sessionId"
        :attachment-id="target.attachmentId"
        :file-type="target.fileType"
        :file-name="target.fileName"
        :active="visible"
        fill-height
      />
    </section>
  </SheetContent>
  </Sheet>
</template>

<style scoped lang="less">
.chat-attachment-drawer-header {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  width: 100%;
  padding-right: 32px;
}

.chat-attachment-drawer-header-icon {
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

.chat-attachment-drawer-header-text {
  flex: 1 1 auto;
  min-width: 0;
}

.chat-attachment-drawer-header-title {
  font-size: var(--app-text-base);
  font-weight: 500;
  line-height: 20px;
  color: var(--td-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chat-attachment-drawer-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.chat-attachment-drawer-resize-overlay {
  position: fixed;
  inset: 0;
  z-index: 3001;
  cursor: col-resize;
}

.chat-attachment-drawer-resize-handle {
  position: fixed;
  top: 0;
  bottom: 0;
  width: 12px;
  margin-left: -6px;
  // Its inline right is the drawer width; a docked assistant panel adds to it.
  margin-right: var(--assistant-dock-width, 0px);
  z-index: 3002;
  cursor: col-resize;
  display: flex;
  align-items: center;
  justify-content: center;
}

.chat-attachment-drawer-resize-line {
  width: 2px;
  height: 48px;
  border-radius: 1px;
  background: var(--td-component-border);
  opacity: 0.55;
  transition: opacity var(--app-motion-fast) ease, background var(--app-motion-fast) ease;
}

.chat-attachment-drawer-resize-handle:hover .chat-attachment-drawer-resize-line,
.chat-attachment-drawer-resize-handle--active .chat-attachment-drawer-resize-line {
  opacity: 1;
  background: var(--td-brand-color);
}
</style>

<style lang="less">
/* Tiroir téléporté dans body : styles globaux. */
.chat-attachment-preview-drawer {
  .chat-attachment-preview-drawer__header {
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

  .chat-attachment-preview-drawer__body {
    padding: 12px 16px 16px;
    overflow: hidden;
  }
}

.chat-attachment-preview-drawer--resizing {
  transition: none !important;

  .chat-attachment-drawer-body,
  .document-preview,
  iframe,
  .pdf-iframe {
    pointer-events: none;
    user-select: none;
  }
}
</style>
