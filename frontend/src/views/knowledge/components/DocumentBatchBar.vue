<script setup lang="ts">
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import { Button } from '@/components/ui/button'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Spinner } from '@/components/ui/spinner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import FolderPickerMenu, { type FolderOption } from './FolderPickerMenu.vue';

defineProps<{
  count: number;
  deleteLoading?: boolean;
  reparseLoading?: boolean;
  tagLoading?: boolean;
  downloadLoading?: boolean;
  canDownload?: boolean;
  canMutate?: boolean;
  // When true the bar stays visible even with 0 selections, so users can exit
  // batch mode from here without selecting anything first.
  visible?: boolean;
  /** Hidden when the knowledge base has no folder structure to file into. */
  showMoveToFolder?: boolean;
  folderOptions?: FolderOption[];
}>();

const emit = defineEmits<{
  (e: 'cancel'): void;
  (e: 'delete'): void;
  (e: 'reparse'): void;
  (e: 'batchTag'): void;
  (e: 'moveToFolder', folderPath: string): void;
  (e: 'download'): void;
  (e: 'selectLoaded'): void;
}>();

const { t } = useI18n();

const folderPickerVisible = ref(false);
</script>

<template>
  <transition name="batch-bar-fade">
    <div v-if="visible || count > 0" class="doc-batch-bar" role="region"
      :aria-label="t('knowledgeBase.selectedCount', { count })">
      <div class="batch-bar-inner">
        <div class="batch-bar-left">
          <span class="batch-bar-count">{{ t('knowledgeBase.selectedCount', { count }) }}</span>
          <Button variant="ghost" size="sm" :disabled="downloadLoading" @click="emit('selectLoaded')" class="batch-bar-clear">
            {{ t('knowledgeBase.selectLoaded') }}
          </Button>
          <Button variant="ghost" size="sm" :disabled="downloadLoading" @click="emit('cancel')" class="batch-bar-clear">
            {{ t('knowledgeBase.clearSelection') }}
          </Button>
        </div>
        <div class="batch-bar-actions">
          <slot name="assistant" />
          <GsTooltip v-if="canDownload" :content="t('knowledgeBase.batchDownloadHint')">
            <span class="batch-download-trigger">
              <Button size="sm" :disabled="(count === 0 || count > 200 || deleteLoading || reparseLoading || tagLoading || downloadLoading) || (downloadLoading)" @click="emit('download')"><Spinner v-if="downloadLoading" /><AppIcon v-else name="download" :size="14" />
                
                {{ t(downloadLoading ? 'knowledgeBase.batchDownloading' : 'knowledgeBase.batchDownload') }}
              </Button>
            </span>
          </GsTooltip>

          <GsConfirm v-if="canMutate" :content="t('knowledgeBase.confirmBatchReparseDocument', { count })" @confirm="emit('reparse')" :confirm-text="t('knowledgeBase.confirmBatchReparse')">
            <Button variant="outline" size="sm" :disabled="(count === 0 || deleteLoading || reparseLoading || tagLoading || downloadLoading) || (reparseLoading)" @click.stop><Spinner v-if="reparseLoading" /><AppIcon v-else name="refresh" :size="14" />
              
              {{ t('knowledgeBase.rebuildDocument') }}
            </Button>
          </GsConfirm>

          <Button variant="outline" size="sm" :disabled="(count === 0 || deleteLoading || reparseLoading || tagLoading || downloadLoading) || (tagLoading)" v-if="canMutate" @click="emit('batchTag')"><Spinner v-if="tagLoading" /><AppIcon v-else name="tag" :size="14" />
            
            {{ t('knowledgeBase.batchTag') }}
          </Button>

          <Popover v-if="canMutate && showMoveToFolder" v-model:open="folderPickerVisible">
<PopoverTrigger as-child><Button variant="outline" size="sm" :disabled="count === 0 || deleteLoading || reparseLoading || tagLoading || downloadLoading"><AppIcon name="folder" :size="14" />
              
              {{ t('knowledgeBase.moveToFolder.action') }}
            </Button></PopoverTrigger>
<PopoverContent side="top" class="gs-ui w-auto p-1 card-more">
              <div class="card-menu">
                <FolderPickerMenu :options="folderOptions || []"
                  @confirm="(path: string) => { folderPickerVisible = false; emit('moveToFolder', path) }" />
              </div>
            </PopoverContent>
</Popover>

          <GsConfirm v-if="canMutate" :content="t('knowledgeBase.confirmBatchDeleteDocument', { count })" @confirm="emit('delete')" :confirm-text="t('knowledgeBase.confirmDelete')" destructive>
            <Button variant="outline" size="sm" :disabled="(count === 0 || deleteLoading || reparseLoading || tagLoading || downloadLoading) || (deleteLoading)" @click.stop class="text-destructive hover:text-destructive"><Spinner v-if="deleteLoading" /><AppIcon v-else name="delete" :size="14" />
              
              {{ t('knowledgeBase.batchDelete') }}
            </Button>
          </GsConfirm>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped lang="less">
.doc-batch-bar {
  position: relative;
  z-index: 5;
  width: 100%;
  max-width: 920px;
  margin: 0 auto;
  padding: 0 4px;
  box-sizing: border-box;
}

.batch-bar-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.08);
}

.batch-bar-left {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 4px;
  min-width: 0;
  flex: 0 0 auto;
}

.batch-bar-count {
  font-size: var(--app-text-md);
  font-weight: 500;
  color: var(--td-text-color-secondary);
  white-space: nowrap;
}

.batch-bar-clear {
  flex-shrink: 0;
  padding: 0 6px !important;
  height: 28px !important;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary) !important;

  &:hover {
    color: var(--td-text-color-primary) !important;
  }
}

.batch-bar-actions {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

.batch-bar-actions > * { flex-shrink: 0; }

.batch-download-trigger {
  display: inline-flex;
}

.batch-bar-fade-enter-active,
.batch-bar-fade-leave-active {
  transition: transform var(--app-motion-base) ease, opacity var(--app-motion-base) ease;
}

.batch-bar-fade-enter-from,
.batch-bar-fade-leave-to {
  opacity: 0;
  transform: translateY(6px);
}
</style>
