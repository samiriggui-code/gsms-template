<template>
  <div class="result-row gs-ui" :class="{ 'result-row--has-preview': showPopup }">
    <span class="result-row__index">#{{ index }}</span>
    <span class="result-row__title" :title="title">{{ title }}</span>
    <span v-if="meta" class="result-row__meta">{{ meta }}</span>

    <HoverCard v-if="showPopup" :open-delay="100" :close-delay="100">
      <HoverCardTrigger as-child>
        <span class="result-row__preview" :aria-label="$t('chat.previewContent')">
          <AppIcon name="browse" />
        </span>
      </HoverCardTrigger>
      <HoverCardContent side="bottom" align="start"
        :class="`gs-ui tool-result-popup tool-result-popup-${popupKey} w-[400px] max-w-[500px] border-0 bg-transparent p-0 shadow-none`">
        <ContentPopup
          :content="content"
          :chunks="chunks"
          :chunk-id="chunkId"
          :knowledge-id="knowledgeId"
          :highlight="highlight"
          :regex="regex"
        />
      </HoverCardContent>
    </HoverCard>
  </div>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue';
import { HoverCard, HoverCardContent, HoverCardTrigger } from '@/components/ui/hover-card';
import ContentPopup from './ContentPopup.vue';

interface ChunkContent {
  content: string;
  chunk_id?: string;
  knowledge_id?: string;
}

withDefaults(
  defineProps<{
    index: number;
    title: string;
    meta?: string;
    popupKey: string | number;
    showPopup?: boolean;
    content?: string;
    chunks?: ChunkContent[];
    chunkId?: string;
    knowledgeId?: string;
    highlight?: string;
    regex?: boolean;
  }>(),
  { showPopup: true },
);
</script>

<style lang="less" scoped>
.result-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  padding: 4px 8px;
  border-radius: var(--app-radius-xs);
  font-size: var(--app-text-sm);
  line-height: 1.4;
  user-select: none;

  &--has-preview:hover {
    background: var(--td-bg-color-secondarycontainer);

    .result-row__preview {
      opacity: 1;
    }
  }
}

.result-row__preview {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: var(--app-radius-xs);
  font-size: var(--app-text-base);
  color: var(--td-text-color-placeholder);
  cursor: pointer;
  opacity: 0.5;
  transition: opacity var(--app-motion-fast) ease, color var(--app-motion-fast) ease, background var(--app-motion-fast) ease;

  &:hover {
    opacity: 1;
    color: var(--td-brand-color);
    background: var(--td-bg-color-container);
  }
}

.result-row__index {
  flex-shrink: 0;
  min-width: 22px;
  font-size: var(--app-text-xs);
  font-weight: 600;
  color: var(--td-text-color-placeholder);
}

.result-row__title {
  flex: 1;
  min-width: 0;
  font-weight: 500;
  color: var(--td-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-row__meta {
  flex-shrink: 0;
  font-size: var(--app-text-xs);
  font-weight: 400;
  color: var(--td-text-color-placeholder);
}
</style>

