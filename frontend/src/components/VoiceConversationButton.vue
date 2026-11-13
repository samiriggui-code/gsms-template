<template>
  <GsTooltip v-if="available" class="gs-ui" :content="$t('voice.conversation.open')" side="top">
    <button
      type="button"
      class="control-btn voice-conversation-btn"
      :class="{ 'is-active': active }"
      :disabled="disabled"
      :aria-label="$t('voice.conversation.open')"
      :aria-pressed="active"
      data-testid="voice-conversation-open"
      @click="open(scope)"
    >
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
        stroke-linecap="round" aria-hidden="true">
        <path d="M4 10v4M8 7v10M12 4v16M16 7v10M20 10v4" />
      </svg>
    </button>
  </GsTooltip>
</template>

<script setup lang="ts">
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { computed } from 'vue'
import { useVoiceStatus } from '@/composables/useVoice'
import { useVoiceConversation, voiceConversationSupported, type VoiceScope } from '@/composables/useVoiceConversation'

const props = withDefaults(defineProps<{ disabled?: boolean; scope?: VoiceScope }>(), { scope: 'page' })

const { status } = useVoiceStatus()
const { active: voiceActive, scope: voiceScope, open } = useVoiceConversation()
const active = computed(() => voiceActive.value && voiceScope.value === props.scope)

// Shown only when the workspace can both transcribe and speak, and the
// browser can record: a button that cannot work is not shown.
const available = computed(() => Boolean(status.value?.dictation && status.value?.read_aloud) && voiceConversationSupported())
</script>

<style lang="less" scoped>
// Rond plein avec une onde, comme le bouton « mode vocal » des applications de discussion.
.voice-conversation-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: var(--td-radius-circle);
  color: var(--td-text-color-anti);
  background: var(--td-brand-color);

  &:hover:not(:disabled) {
    background: var(--td-brand-color-hover);
  }

  &.is-active {
    color: var(--td-text-color-anti);
    background: var(--td-brand-color-active);
  }

  &:disabled {
    cursor: not-allowed;
    opacity: 0.6;
  }

  &:focus-visible {
    outline: 2px solid var(--td-brand-color);
    outline-offset: 2px;
  }
}
</style>
