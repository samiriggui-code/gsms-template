<template>
  <div class="kb-upload-source-dropdown gs-ui">
    <input
      ref="fileInputRef"
      type="file"
      class="hidden-file-input"
      multiple
      :accept="acceptFileTypes || undefined"
      @change="(e) => handleFilesChange(e, false)"
    />
    <input
      ref="folderInputRef"
      type="file"
      class="hidden-file-input"
      webkitdirectory
      multiple
      @change="(e) => handleFilesChange(e, true)"
    />

    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <GsTooltip :content="tooltipText" side="top">
          <Button variant="ghost" size="sm" :class="['kb-upload-source-trigger', triggerClass]" :data-guide="dataGuide || undefined" :aria-label="tooltipText">
            <component v-if="triggerIconComponent" :is="triggerIconComponent" :size="18" :stroke-width="1.7" class="kb-source-icon" />
            <AppIcon v-else :name="triggerIcon" :size="18" />
            <span v-if="triggerLabel">{{ triggerLabel }}</span>
          </Button>
        </GsTooltip>
      </DropdownMenuTrigger>
      <DropdownMenuContent :side="menuSide" :align="menuAlign" class="gs-ui">
        <DropdownMenuItem v-for="opt in dropdownOptions" :key="opt.value" @select="handleActionSelect({ value: opt.value })">
          <component :is="opt.icon" :size="18" :stroke-width="1.7" class="kb-source-icon" />
          {{ opt.content }}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>

    <Dialog v-model:open="urlDialogVisible">
      <DialogContent class="gs-ui sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>{{ t('knowledgeBase.importURLTitle') }}</DialogTitle>
          <DialogDescription class="sr-only">{{ t('knowledgeBase.urlTip') }}</DialogDescription>
        </DialogHeader>
      <div class="url-import-form">
        <div class="url-input-label">{{ t('knowledgeBase.urlLabel') }}</div>
        <Input v-model="urlInputValue" :placeholder="t('knowledgeBase.urlPlaceholder')" autofocus @keydown.enter="handleUrlDialogConfirm" />
        <div class="url-input-tip">{{ t('knowledgeBase.urlTip') }}</div>
      </div>
        <DialogFooter>
          <Button variant="outline" @click="handleUrlDialogCancel">{{ t('common.cancel') }}</Button>
          <Button @click="handleUrlDialogConfirm">{{ t('common.confirm') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { FilePlusIcon, FolderPlusIcon, LinkIcon, PencilIcon, PlusIcon, UploadIcon } from '@lucide/vue'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { filterUploadFiles } from '../utils/uploadSources'

const props = withDefaults(defineProps<{
  acceptFileTypes?: string
  supportedFileTypes?: string[]
  includeManual?: boolean
  triggerIcon?: string
  triggerLabel?: string
  triggerClass?: string
  dataGuide?: string
  tooltip?: string
  placement?: 'top' | 'bottom' | 'bottom-right' | 'bottom-left'
}>(), {
  acceptFileTypes: '',
  supportedFileTypes: () => [],
  includeManual: false,
  triggerIcon: 'file-add',
  triggerClass: '',
  dataGuide: '',
  tooltip: '',
  placement: 'bottom-right',
})

const emit = defineEmits<{
  files: [files: File[]]
  url: [url: string]
  manual: []
}>()

const { t } = useI18n()

const fileInputRef = ref<HTMLInputElement | null>(null)
const folderInputRef = ref<HTMLInputElement | null>(null)
const urlDialogVisible = ref(false)
const urlInputValue = ref('')

const tooltipText = computed(() => props.tooltip || t('knowledgeBase.addDocument'))

const triggerIconComponent = computed(() => ({
  add: PlusIcon,
  'file-add': FilePlusIcon,
  upload: UploadIcon,
}[props.triggerIcon]));

// Placement du menu (mêmes valeurs qu'avant : top, bottom, bottom-right, bottom-left).
const menuSide = computed(() => (props.placement === 'top' ? 'top' : 'bottom'))
const menuAlign = computed(() => (props.placement === 'bottom-left' ? 'start' : props.placement === 'bottom-right' ? 'end' : 'center'))

const dropdownOptions = computed(() => {
  const options = [
    {
      content: t('upload.uploadDocument'),
      value: 'upload',
      icon: FilePlusIcon,
    },
    {
      content: t('upload.uploadFolder'),
      value: 'uploadFolder',
      icon: FolderPlusIcon,
    },
    {
      content: t('knowledgeBase.importURL'),
      value: 'importURL',
      icon: LinkIcon,
    },
  ]
  if (props.includeManual) {
    options.push({
      content: t('upload.onlineEdit'),
      value: 'manualCreate',
      icon: PencilIcon,
    })
  }
  return options
})

const handleActionSelect = (data: { value: string }) => {
  switch (data.value) {
    case 'upload':
      fileInputRef.value?.click()
      break
    case 'uploadFolder':
      folderInputRef.value?.click()
      break
    case 'importURL':
      urlInputValue.value = ''
      urlDialogVisible.value = true
      break
    case 'manualCreate':
      emit('manual')
      break
    default:
      break
  }
}

const notifyFilterResult = (result: ReturnType<typeof filterUploadFiles>, emptyAllSkippedKey: string) => {
  const { validFiles, skippedCount, videoFilteredCount } = result
  if (validFiles.length === 0) {
    if (skippedCount > 0) {
      toast.warning(t(emptyAllSkippedKey))
    }
    return false
  }
  if (videoFilteredCount > 0) {
    toast.warning(t('knowledgeBase.videosFilteredNoVLM', { count: videoFilteredCount }))
  }
  if (skippedCount > 0) {
    toast.warning(t('knowledgeBase.filesSkippedNoEngine', { count: skippedCount }))
  }
  return true
}

const handleFilesChange = (event: Event, fromFolder: boolean) => {
  const input = event.target as HTMLInputElement
  const files = input.files
  if (!files || files.length === 0) return

  const result = filterUploadFiles(files, {
    supportedFileTypes: props.supportedFileTypes,
    fromFolder,
    multiFile: files.length > 1,
  })

  if (!notifyFilterResult(result, 'knowledgeBase.allFilesSkippedNoEngine')) {
    input.value = ''
    return
  }

  emit('files', result.validFiles)
  input.value = ''
}

const handleUrlDialogConfirm = () => {
  const url = urlInputValue.value.trim()
  if (!url) {
    toast.warning(t('knowledgeBase.urlRequired'))
    return
  }
  try {
    new URL(url)
  } catch {
    toast.warning(t('knowledgeBase.invalidURL'))
    return
  }
  urlDialogVisible.value = false
  urlInputValue.value = ''
  emit('url', url)
}

const handleUrlDialogCancel = () => {
  urlDialogVisible.value = false
  urlInputValue.value = ''
}

const openUrlDialog = () => {
  urlInputValue.value = ''
  urlDialogVisible.value = true
}

defineExpose({ openUrlDialog })
</script>

<style lang="less" scoped>
.hidden-file-input {
  position: absolute;
  width: 0;
  height: 0;
  opacity: 0;
  pointer-events: none;
}

.kb-upload-source-trigger {
  color: var(--td-text-color-secondary);

  &:hover {
    color: var(--td-brand-color);
  }
}

.url-import-form {
  .url-input-label {
    margin-bottom: 8px;
    font-size: var(--app-text-base);
    font-weight: 500;
    color: var(--td-text-color-primary);
  }

  .url-input-tip {
    margin-top: 8px;
    font-size: var(--app-text-sm);
    line-height: 1.5;
    color: var(--td-text-color-placeholder);
  }
}
</style>

<style lang="less">
// Use consistent rounded strokes for this small family of document-source actions.
.kb-source-icon path {
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
