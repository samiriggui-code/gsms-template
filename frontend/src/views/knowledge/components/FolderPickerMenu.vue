<template>
  <div class="folder-picker gs-ui">
    <Button v-if="showBack" type="button" variant="ghost"
      class="mb-0.5 h-auto w-full justify-start gap-1.5 rounded-none border-b px-2.5 py-1.5 has-[>svg]:px-2.5 text-sm font-normal"
      @click.stop="emit('back')">
      <AppIcon name="chevron-left" :size="16" />
      <span>{{ t('knowledgeBase.moveToFolder.action') }}</span>
    </Button>

    <div ref="listRef" class="folder-picker__list">
      <template v-for="row in renderRows" :key="row.key">
        <div
          v-if="row.kind === 'folder'"
          :data-folder-path="row.path || undefined"
          class="folder-picker__item"
          :class="{ current: effectiveCurrentPath === row.path }"
          :style="{ '--folder-picker-depth': row.depth }"
          :title="row.path || undefined"
          @click.stop="choose(row.path)"
        >
          <AppIcon :name="row.isRoot ? 'folder-open' : 'folder'" class="folder-picker__icon" />
          <span class="folder-picker__name">{{ row.label }}</span>
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            class="folder-picker__add -mr-0.5 size-[22px] text-muted-foreground hover:bg-muted hover:text-primary"
            :title="row.isRoot
              ? t('knowledgeBase.moveToFolder.newFolderAddRoot')
              : t('knowledgeBase.moveToFolder.newFolderAddUnder', { folder: row.label })"
            :aria-label="row.isRoot
              ? t('knowledgeBase.moveToFolder.newFolderAddRoot')
              : t('knowledgeBase.moveToFolder.newFolderAddUnder', { folder: row.label })"
            @click.stop="startCreatingUnder(row.path)"
          >
            <AppIcon name="folder-add" />
          </Button>
          <AppIcon v-if="effectiveCurrentPath === row.path" name="check" class="folder-picker__current" />
        </div>

        <div
          v-else
          class="folder-picker__item folder-picker__item--create"
          :style="{ '--folder-picker-depth': row.depth }"
          @click.stop
        >
          <AppIcon name="folder" class="folder-picker__icon" />
          <Input
            ref="newFolderInputRef"
            v-model.trim="newFolderName"
            class="h-6 min-w-0 flex-1 rounded-sm border-primary px-1.5 py-0 text-[13px] md:text-[13px]"
            :placeholder="t('knowledgeBase.moveToFolder.newFolderPlaceholder')"
            @keydown.enter.stop="commitNewFolder"
            @keydown.esc.stop="cancelCreating"
          />
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { folderOptionFromPath, joinFolderPath, normalizeFolderPath, sortFolderOptions } from '../folderTree'

export type FolderOption = { path: string; name: string; depth: number }

type FolderRow = {
  kind: 'folder'
  key: string
  path: string
  label: string
  depth: number
  isRoot?: boolean
}

type CreateRow = {
  kind: 'create'
  key: string
  parentPath: string
  depth: number
}

type RenderRow = FolderRow | CreateRow

const props = withDefaults(defineProps<{
  options: FolderOption[]
  currentPath?: string
  showBack?: boolean
  allowReselect?: boolean
}>(), {
  currentPath: '',
  showBack: false,
  allowReselect: false,
})

const emit = defineEmits<{
  back: []
  confirm: [folderPath: string]
  create: [folderPath: string]
}>()

const { t } = useI18n()

const creatingUnder = ref<string | null>(null)
const newFolderName = ref('')
// Champ shadcn dans un v-for : la ref peut être un tableau d'instances ; l'<input> est leur racine ($el).
const newFolderInputRef = ref<unknown>(null)
function focusNewFolderInput() {
  const refValue = newFolderInputRef.value
  const instance = (Array.isArray(refValue) ? refValue[0] : refValue) as { $el?: HTMLElement } | HTMLElement | null | undefined
  const el = instance && '$el' in instance ? instance.$el : instance
  ;(el as HTMLElement | null | undefined)?.focus?.()
}
const listRef = ref<HTMLElement | null>(null)
const localCreatedPaths = ref<string[]>([])
const selectedPath = ref<string | null>(null)

const effectiveCurrentPath = computed(() =>
  selectedPath.value !== null ? selectedPath.value : (props.currentPath ?? ''),
)

const displayOptions = computed(() => {
  const byPath = new Map<string, FolderOption>()
  props.options.forEach((option) => byPath.set(option.path, option))
  localCreatedPaths.value.forEach((path) => {
    if (!byPath.has(path)) byPath.set(path, folderOptionFromPath(path))
  })
  return sortFolderOptions([...byPath.values()])
})

const renderRows = computed<RenderRow[]>(() => {
  const rows: RenderRow[] = [{
    kind: 'folder',
    key: 'root',
    path: '',
    label: t('knowledgeBase.folderTree.rootRow'),
    depth: 0,
    isRoot: true,
  }]

  if (creatingUnder.value === '') {
    rows.push({
      kind: 'create',
      key: 'create-root',
      parentPath: '',
      depth: childCreateDepth(''),
    })
  }

  displayOptions.value.forEach((option) => {
    rows.push({
      kind: 'folder',
      key: option.path,
      path: option.path,
      label: option.name,
      depth: option.depth,
    })
    if (creatingUnder.value === option.path) {
      rows.push({
        kind: 'create',
        key: `create-${option.path}`,
        parentPath: option.path,
        depth: childCreateDepth(option.path),
      })
    }
  })

  return rows
})

watch(
  creatingUnder,
  async (value) => {
    if (value === null) return
    await nextTick()
    focusNewFolderInput()
  },
)

watch(
  () => props.options,
  (options) => {
    const existing = new Set(options.map((option) => option.path))
    localCreatedPaths.value = localCreatedPaths.value.filter((path) => !existing.has(path))
  },
  { deep: true },
)

watch(
  () => props.currentPath,
  () => {
    selectedPath.value = null
  },
)

function childCreateDepth(parentPath: string): number {
  return parentPath.split('/').filter(Boolean).length
}

const choose = (path: string) => {
  if (path === effectiveCurrentPath.value && !props.allowReselect) return
  selectedPath.value = path
  emit('confirm', path)
}

const startCreatingUnder = (parentPath: string) => {
  if (creatingUnder.value === parentPath) {
    cancelCreating()
    return
  }
  creatingUnder.value = parentPath
  newFolderName.value = ''
}

const cancelCreating = () => {
  creatingUnder.value = null
  newFolderName.value = ''
}

const scrollToFolder = async (path: string) => {
  await nextTick()
  const row = listRef.value?.querySelector(`[data-folder-path="${CSS.escape(path)}"]`)
  row?.scrollIntoView({ block: 'nearest' })
}

const commitNewFolder = async () => {
  if (creatingUnder.value === null) return
  const name = normalizeFolderPath(newFolderName.value)
  if (!name) return
  const path = joinFolderPath(creatingUnder.value, name)
  if (displayOptions.value.some((option) => option.path === path)) {
    toast.warning(t('knowledgeBase.moveToFolder.duplicate'))
    return
  }

  if (!localCreatedPaths.value.includes(path)) {
    localCreatedPaths.value = [...localCreatedPaths.value, path]
  }
  creatingUnder.value = null
  newFolderName.value = ''
  emit('create', path)
  await scrollToFolder(path)
}
</script>

<style scoped lang="less">
.folder-picker {
  --folder-picker-indent: 12px;
  min-width: 208px;
  max-width: 280px;
}

.folder-picker__list {
  max-height: 260px;
  overflow-y: auto;
  scrollbar-width: thin;

  &::-webkit-scrollbar {
    width: 4px;
  }

  &::-webkit-scrollbar-thumb {
    border-radius: 2px;
    background: var(--td-scrollbar-color);
  }
}

.folder-picker__item {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  box-sizing: border-box;
  padding: 0 8px 0 calc(var(--folder-picker-depth, 0) * var(--folder-picker-indent) + 10px);
  border-radius: var(--app-radius-xs);
  color: var(--td-text-color-primary);
  font-family: var(--app-font-family);
  font-size: var(--app-text-base);
  font-weight: 400;
  line-height: 20px;
  cursor: pointer;
  transition: background var(--app-motion-fast) ease;

  &:hover {
    background: var(--td-bg-color-container-hover);

    .folder-picker__add {
      opacity: 1;
      pointer-events: auto;
    }
  }

  &.current {
    color: var(--td-text-color-placeholder);
    cursor: default;

    &:hover {
      background: transparent;

      .folder-picker__add {
        opacity: 1;
        pointer-events: auto;
      }
    }
  }

  &--create {
    cursor: default;

    &:hover {
      background: transparent;
    }
  }
}

.folder-picker__icon {
  flex: 0 0 auto;
  font-size: var(--app-text-lg);
  color: var(--td-text-color-placeholder);
}

.folder-picker__name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.folder-picker__add {
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--app-motion-fast) ease, color var(--app-motion-fast) ease, background var(--app-motion-fast) ease;
}

.folder-picker__current {
  flex: 0 0 auto;
  font-size: var(--app-text-base);
  color: var(--td-text-color-placeholder);
}

</style>
