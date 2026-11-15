<template>
  <teleport to="body">
    <div
      v-if="visible"
      class="skill-files-drawer-resize-handle"
      :class="{ 'skill-files-drawer-resize-handle--active': resizing }"
      :style="{ right: `${drawerWidth}px`, '--skill-files-drawer-travel': `${drawerWidth}px` }"
      role="separator"
      aria-orientation="vertical"
      @mousedown.prevent="onResizeStart"
    >
      <div class="skill-files-drawer-resize-line" />
    </div>
  </teleport>
  <Sheet :open="visible" @update:open="onOpenChange">
    <SheetContent
      side="right"
      :class="['skill-files-drawer gs-ui max-w-[100vw] gap-0 p-0 sm:max-w-[100vw] [&>button:last-child]:hidden', { 'skill-files-drawer--resizing transition-none': resizing }]"
      :style="{ width: `${drawerWidth}px` }"
      @interact-outside="onInteractOutside"
    >
      <SheetTitle class="sr-only">{{ skillName }}</SheetTitle>
      <SheetDescription class="sr-only">{{ $t('settings.sandbox.skillFilesTitle') }}</SheetDescription>
      <div class="skill-files-drawer__shell">
        <header class="skill-files-drawer__head">
          <div class="skill-files-drawer__head-icon">
            <FolderIcon :size="18" aria-hidden="true" />
          </div>
          <div class="skill-files-drawer__head-text">
            <div class="skill-files-drawer__title">{{ skillName }}</div>
            <div class="skill-files-drawer__subtitle">{{ $t('settings.sandbox.skillFilesTitle') }}</div>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            class="skill-files-drawer__close"
            :title="$t('common.close')"
            :aria-label="$t('common.close')"
            @click="onClose"
          >
            <XIcon :size="16" aria-hidden="true" />
          </Button>
        </header>
        <SkillFilesPanel
          v-if="visible && (catalogId || (configId && skillId))"
          :config-id="configId"
          :skill-id="skillId"
          :catalog-id="catalogId"
          :drawer-width="drawerWidth"
        />
      </div>
    </SheetContent>
  </Sheet>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { FolderIcon, XIcon } from '@lucide/vue'
import SkillFilesPanel from '@/components/SkillFilesPanel.vue'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'

const WIDTH_KEY = 'skill-files-drawer:width'
const DEFAULT_WIDTH = 720
const MIN_WIDTH = 480

const props = defineProps<{
  visible: boolean
  configId?: string
  skillId?: string
  catalogId?: string
  skillName: string
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
}>()

const drawerWidth = ref(DEFAULT_WIDTH)
const resizing = ref(false)

let resizeStartX = 0
let resizeStartWidth = 0

function maxWidth() {
  return Math.min(1200, Math.max(MIN_WIDTH, Math.floor(window.innerWidth * 0.92)))
}

function clampWidth(width: number) {
  return Math.max(MIN_WIDTH, Math.min(maxWidth(), Math.round(width)))
}

function loadWidth() {
  try {
    const raw = localStorage.getItem(WIDTH_KEY)
    const parsed = raw ? parseInt(raw, 10) : NaN
    if (!Number.isNaN(parsed)) drawerWidth.value = clampWidth(parsed)
  } catch {
    /* ignore */
  }
}

function persistWidth() {
  try {
    localStorage.setItem(WIDTH_KEY, String(drawerWidth.value))
  } catch {
    /* ignore */
  }
}

function onResizeStart(e: MouseEvent) {
  resizing.value = true
  resizeStartX = e.clientX
  resizeStartWidth = drawerWidth.value
  document.addEventListener('mousemove', onResizeMove)
  document.addEventListener('mouseup', onResizeEnd)
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
}

function onResizeMove(e: MouseEvent) {
  drawerWidth.value = clampWidth(resizeStartWidth + (resizeStartX - e.clientX))
}

function onResizeEnd() {
  document.removeEventListener('mousemove', onResizeMove)
  document.removeEventListener('mouseup', onResizeEnd)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  resizing.value = false
  persistWidth()
}

function cleanupResize() {
  document.removeEventListener('mousemove', onResizeMove)
  document.removeEventListener('mouseup', onResizeEnd)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  resizing.value = false
}

function onWindowResize() {
  drawerWidth.value = clampWidth(drawerWidth.value)
}

function onClose() {
  emit('update:visible', false)
}

function onOpenChange(open: boolean) {
  if (!open) onClose()
}

// Les poignées (largeur du tiroir, séparation de l'arborescence) sont hors du
// tiroir : les saisir ne doit pas le fermer.
function onInteractOutside(e: Event) {
  const target = ((e as CustomEvent).detail?.originalEvent?.target ?? e.target) as HTMLElement | null
  if (target?.closest?.('.skill-files-drawer-resize-handle, .skill-files-split-handle')) e.preventDefault()
}

watch(
  () => props.visible,
  (open) => {
    if (open) loadWidth()
  },
)

onMounted(() => {
  loadWidth()
  window.addEventListener('resize', onWindowResize, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('resize', onWindowResize)
  cleanupResize()
})
</script>

<style scoped>
.skill-files-drawer__shell {
  display: flex;
  flex-direction: column;
  flex: 1;
  height: 100%;
  min-height: 0;
  width: 100%;
  overflow: hidden;
  background: var(--background);
}

.skill-files-drawer__head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
  padding: 14px 18px;
  border-bottom: 1px solid var(--border);
}

.skill-files-drawer__head-icon {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: calc(var(--radius) - 2px);
  display: flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in srgb, var(--primary) 10%, transparent);
  color: var(--primary);
}

.skill-files-drawer__head-text {
  min-width: 0;
  flex: 1;
}

.skill-files-drawer__title {
  font-size: var(--app-text-lg);
  font-weight: 600;
  line-height: 1.4;
  color: var(--foreground);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.skill-files-drawer__subtitle {
  margin-top: 2px;
  font-size: var(--app-text-sm);
  line-height: 1.4;
  color: var(--muted-foreground);
}

.skill-files-drawer__close {
  flex-shrink: 0;
  color: var(--muted-foreground);
}
</style>

<style>
.skill-files-drawer {
  overflow: hidden;
}

.skill-files-drawer-resize-handle {
  position: fixed;
  top: 0;
  bottom: 0;
  width: 12px;
  margin-left: -6px;
  /* Its inline right is the drawer width; a docked assistant panel adds to it. */
  margin-right: var(--assistant-dock-width, 0px);
  cursor: col-resize;
  /* Au-dessus du tiroir shadcn (z-[3000]). */
  z-index: 3002;
  /* Un tiroir modal coupe les clics sur le body : la poignée reste saisissable. */
  pointer-events: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  animation: skill-files-drawer-resize-handle-in 0.28s cubic-bezier(0.38, 0, 0.24, 1) both;
}

@keyframes skill-files-drawer-resize-handle-in {
  from {
    transform: translateX(var(--skill-files-drawer-travel));
  }

  to {
    transform: translateX(0);
  }
}

.skill-files-drawer-resize-line {
  width: 2px;
  height: 48px;
  border-radius: 1px;
  background: var(--input);
  opacity: 0.55;
  transition: opacity var(--app-motion-fast) ease, background var(--app-motion-fast) ease;
}

.skill-files-drawer-resize-handle:hover .skill-files-drawer-resize-line,
.skill-files-drawer-resize-handle--active .skill-files-drawer-resize-line {
  opacity: 1;
  background: var(--primary);
}

@media (max-width: 640px) {
  .skill-files-drawer-resize-handle {
    display: none;
  }
}
</style>
