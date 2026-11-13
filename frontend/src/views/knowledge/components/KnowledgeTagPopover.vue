<template>
  <div class="knowledge-tag-anchor" @click.stop @mousedown.stop>
    <Popover :open="visible" @update:open="changeVisible">
      <PopoverTrigger as-child :disabled="disabled">
        <span class="knowledge-tag-trigger">
          <slot />
        </span>
      </PopoverTrigger>
      <PopoverContent align="start" class="knowledge-tag-popover gs-ui w-auto p-2"
        @interact-outside="(e) => { if (busy || saving) e.preventDefault() }">
        <section v-if="visible" class="tag-popover-panel" :aria-label="$t('knowledgeBase.tagEditDialogHeading')">
          <KnowledgeTagPicker :kb-id="kbId" :selected-ids="selectedIds" @update:selected-ids="selectedIds = $event"
            @busy-change="busy = $event" @changed="emit('changed', $event)" />
          <footer class="tag-popover-footer">
            <span>{{ $t('knowledgeBase.tagSelectedCount', { count: selectedIds.length }) }}</span>
            <Button size="sm" variant="ghost" :disabled="busy || saving" @click="changeVisible(false)">{{ $t('common.cancel') }}</Button>
            <Button size="sm" :disabled="busy || saving" @click="save"><Spinner v-if="saving" />{{ $t('common.confirm') }}</Button>
          </footer>
        </section>
      </PopoverContent>
    </Popover>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Spinner } from '@/components/ui/spinner';
import { updateKnowledgeTagBatch } from '@/api/knowledge-base';
import KnowledgeTagPicker from './KnowledgeTagPicker.vue';
const props = defineProps<{
  kbId: string;
  knowledgeId: string;
  tags: { id: string }[];
  visible: boolean;
  disabled?: boolean;
}>();
const emit = defineEmits<{
  'update:visible': [visible: boolean];
  changed: [payload?: { deletedTagId?: string }];
}>();
const { t } = useI18n();
const selectedIds = ref<string[]>([]);
const busy = ref(false);
const saving = ref(false);
watch(() => props.visible, open => {
  if (open) selectedIds.value = props.tags.map(tag => tag.id);
}, { immediate: true });
function changeVisible(visible: boolean) {
  if (busy.value || saving.value || (visible && props.disabled)) return;
  emit('update:visible', visible);
}
async function save() {
  if (busy.value || saving.value) return;
  saving.value = true;
  try {
    await updateKnowledgeTagBatch({ updates: { [props.knowledgeId]: [...selectedIds.value] } });
    toast.success(t('knowledgeBase.tagUpdateSuccess'));
    emit('update:visible', false);
    emit('changed');
  } catch (error: any) {
    toast.error(error?.message || t('common.operationFailed'));
  } finally { saving.value = false; }
}
</script>

<style scoped lang="less">
.knowledge-tag-anchor {
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
  width: auto;
}
.knowledge-tag-trigger {
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
}
.tag-popover-panel { width: min(232px, calc(100vw - 48px)); }
.tag-popover-panel :deep(.knowledge-tag-picker) { margin-top: 0; gap: 6px; }
.tag-popover-panel :deep(.tag-picker-list) { max-height: min(160px, 28vh); }
.tag-popover-panel :deep(.tag-picker-list:has(.tag-picker-empty)) { max-height: none; }
.tag-popover-panel :deep(.tag-picker-empty) { padding: 6px 2px; }
.tag-popover-footer {
  display: flex; align-items: center; gap: 4px; margin-top: 8px; padding-top: 8px;
  border-top: 1px solid var(--td-component-stroke);
  > span { flex: 1; font-size: var(--app-text-sm); color: var(--td-text-color-placeholder); }
}
</style>
