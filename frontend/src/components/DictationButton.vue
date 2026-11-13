<template>
  <GsTooltip v-if="status?.dictation" class="gs-ui" :content="tooltip" side="top">
    <button
      type="button"
      class="control-btn dictation-btn"
      :class="{ 'is-recording': recording }"
      :disabled="disabled || transcribing"
      :aria-label="tooltip"
      :aria-pressed="recording"
      @click="toggle"
    >
      <AppIcon v-if="transcribing" name="loading" class="animate-spin" />
      <svg v-else width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"
        stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect v-if="recording" x="7" y="7" width="10" height="10" rx="2" />
        <template v-else>
          <rect x="9" y="3" width="6" height="11" rx="3" />
          <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
        </template>
      </svg>
    </button>
  </GsTooltip>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { toast } from 'vue-sonner'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDictation, useVoiceStatus, type DictationError } from '@/composables/useVoice'

defineProps<{ disabled?: boolean }>()
const emit = defineEmits<{ (e: 'text', text: string): void }>()

const { t } = useI18n()
const { status } = useVoiceStatus()

const onError = (code: DictationError, message?: string) => {
  toast.error(t(`voice.dictationErrors.${code}`, { message: message || '' }))
}
const { recording, transcribing, start, stop } = useDictation((text) => emit('text', text), onError)

const tooltip = computed(() => {
  if (transcribing.value) return t('voice.transcribing')
  return recording.value ? t('voice.stopDictation') : t('voice.dictate')
})

const toggle = () => {
  if (recording.value) stop()
  else void start()
}
</script>

<style lang="less" scoped>
.dictation-btn {
  background: transparent;

  &.is-recording {
    color: var(--td-error-color);
    background: var(--td-error-color-1);
    animation: dictation-pulse 1.4s ease-in-out infinite;
  }

  &:disabled {
    cursor: not-allowed;
    opacity: 0.6;
  }
}

@keyframes dictation-pulse {
  0%, 100% { box-shadow: 0 0 0 0 rgba(213, 73, 65, 0.35); }
  50% { box-shadow: 0 0 0 4px rgba(213, 73, 65, 0); }
}

@media (prefers-reduced-motion: reduce) {
  .dictation-btn.is-recording { animation: none; }
}
</style>
