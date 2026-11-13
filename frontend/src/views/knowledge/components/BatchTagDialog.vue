<template>
  <Dialog :open="visible" @update:open="(v) => { if (!v) handleClose() }">
    <DialogContent class="batch-tag-dialog gs-ui gap-4 sm:max-w-[420px]" @interact-outside.prevent>
      <DialogTitle class="sr-only">{{ $t('knowledgeBase.batchTagDialogHeading') }}</DialogTitle>
      <DialogDescription class="sr-only">{{ $t('knowledgeBase.batchTagSubtitle', { count }) }}</DialogDescription>
      <div class="batch-tag-heading">
        <div class="batch-tag-heading-row">
          <AppIcon name="discount" :size="16" class="batch-tag-heading-icon" aria-hidden="true" />
          <span class="batch-tag-title">{{ $t('knowledgeBase.batchTagDialogHeading') }}</span>
        </div>
        <p class="batch-tag-subtitle">{{ $t('knowledgeBase.batchTagSubtitle', { count }) }}</p>
      </div>

    <KnowledgeTagPicker v-if="visible" :kb-id="kbId" :selected-ids="selectedIds"
      @update:selected-ids="selectedIds = $event" @changed="emit('tags-changed', $event)" @busy-change="tagBusy = $event" />

    <div class="batch-tag-footer">
      <span class="batch-tag-selected-count">
        {{ $t('knowledgeBase.tagSelectedCount', { count: selectedIds.length }) }}
      </span>
      <div class="batch-tag-footer-right">
        <Button variant="outline" size="sm" :disabled="confirmLoading" @click="handleClose">
          {{ $t('common.cancel') }}
        </Button>
        <Button size="sm" :disabled="(tagBusy) || (confirmLoading)" @click="handleConfirm"><Spinner v-if="confirmLoading" />
          {{ $t('common.confirm') }}
        </Button>
      </div>
    </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref, watch } from 'vue';
import KnowledgeTagPicker from './KnowledgeTagPicker.vue';

const props = defineProps<{
  visible: boolean;
  count: number;
  kbId: string;
  preSelectedTagIds?: string[];
  confirmLoading?: boolean;
}>();
const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void;
  (e: 'confirm', tagIds: string[]): void;
  (e: 'tags-changed', payload?: { deletedTagId?: string }): void;
}>();
const selectedIds = ref<string[]>([]);
const tagBusy = ref(false);
watch(() => props.visible, visible => {
  if (visible) selectedIds.value = [...(props.preSelectedTagIds ?? [])];
}, { immediate: true });

function handleConfirm() {
  if (props.confirmLoading || tagBusy.value) return;
  emit('confirm', [...selectedIds.value]);
}
function handleClose() {
  if (props.confirmLoading || tagBusy.value) return;
  emit('update:visible', false);
}
</script>


<style scoped>
.batch-tag-heading {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding-right: 28px;
}

.batch-tag-heading-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.batch-tag-heading-icon {
  flex-shrink: 0;
  color: var(--td-text-color-secondary);
}

.batch-tag-title {
  color: var(--td-text-color-primary);
  font-size: var(--app-text-lg);
  font-weight: 600;
  line-height: 22px;
  letter-spacing: 0.2px;
}

.batch-tag-subtitle {
  margin: 0;
  min-width: 0;
  overflow: hidden;
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-sm);
  font-weight: 400;
  line-height: 18px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.batch-tag-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--td-component-stroke);
}

.batch-tag-selected-count {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-placeholder);
  white-space: nowrap;
}

.batch-tag-footer-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
</style>
