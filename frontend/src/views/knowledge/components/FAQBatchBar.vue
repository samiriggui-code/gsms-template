<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { confirmDialog } from '@/lib/confirm'

const props = defineProps<{
  count: number
  enabledCount: number
  disabledCount: number
  canEdit: boolean
  canManage: boolean
  tagLoading?: boolean
  statusAction?: 'enable' | 'disable' | null
  deleteLoading?: boolean
}>()

const emit = defineEmits<{
  (event: 'cancel'): void
  (event: 'batchTag'): void
  (event: 'enable'): void
  (event: 'disable'): void
  (event: 'delete'): void
}>()

const { t } = useI18n()

const askDelete = () => {
  void confirmDialog({
    title: t('knowledgeEditor.faq.confirmBatchDelete', { count: props.count }),
    confirmText: t('knowledgeBase.confirmDelete'),
    cancelText: t('common.cancel'),
    destructive: true,
    onConfirm: () => emit('delete'),
  })
}

const actionLoading = computed(() => (
  props.tagLoading
  || props.statusAction != null
  || props.deleteLoading
))
</script>

<template>
  <transition name="faq-batch-bar-fade">
    <div v-if="count > 0 && (canEdit || canManage)" class="gs-ui faq-batch-bar" role="region"
      :aria-label="t('knowledgeBase.selectedCount', { count })">
      <div class="faq-batch-bar__inner">
        <div class="faq-batch-bar__selection">
          <span class="faq-batch-bar__count">{{ t('knowledgeBase.selectedCount', { count }) }}</span>
          <Button variant="ghost" size="sm" :disabled="actionLoading" @click="emit('cancel')">
            {{ t('knowledgeBase.clearSelection') }}
          </Button>
        </div>

        <div class="faq-batch-bar__actions">
          <Button v-if="canEdit" variant="outline" size="sm" :disabled="actionLoading" @click="emit('batchTag')">
            <Spinner v-if="tagLoading" /><AppIcon v-else name="discount" :size="14" />
            {{ t('knowledgeEditor.faq.batchUpdateTag') }}
          </Button>

          <Button v-if="canEdit && disabledCount > 0" variant="outline" size="sm" :disabled="actionLoading"
            @click="emit('enable')">
            <Spinner v-if="statusAction === 'enable'" /><AppIcon v-else name="check-circle" :size="14" />
            {{ t('knowledgeEditor.faq.batchEnable') }}
          </Button>

          <Button v-if="canEdit && enabledCount > 0" variant="outline" size="sm" :disabled="actionLoading"
            @click="emit('disable')">
            <Spinner v-if="statusAction === 'disable'" /><AppIcon v-else name="minus-circle" :size="14" />
            {{ t('knowledgeEditor.faq.batchDisable') }}
          </Button>

          <Button v-if="canManage" variant="outline" size="sm"
            class="text-destructive hover:text-destructive" :disabled="actionLoading" @click.stop="askDelete">
            <Spinner v-if="deleteLoading" /><AppIcon v-else name="delete" :size="14" />
            {{ t('knowledgeEditor.faq.batchDelete') }}
          </Button>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped lang="less">
.faq-batch-bar {
  width: 100%;
  max-width: 760px;
  padding: 0 4px;
  box-sizing: border-box;
}

.faq-batch-bar__inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.08);
}

.faq-batch-bar__selection {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  flex-shrink: 0;
}

.faq-batch-bar__count {
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-md);
  font-weight: 500;
  white-space: nowrap;
}

.faq-batch-bar__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

.faq-batch-bar-fade-enter-active,
.faq-batch-bar-fade-leave-active {
  transition: transform var(--app-motion-base) ease, opacity var(--app-motion-base) ease;
}

.faq-batch-bar-fade-enter-from,
.faq-batch-bar-fade-leave-to {
  opacity: 0;
  transform: translateY(6px);
}

@media (max-width: 760px) {
  .faq-batch-bar__inner {
    align-items: stretch;
    flex-direction: column;
  }

  .faq-batch-bar__actions {
    justify-content: flex-start;
  }
}
</style>
