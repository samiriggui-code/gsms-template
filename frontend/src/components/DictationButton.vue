<template>
  <GsTooltip v-if="status?.dictation" class="gs-ui" :content="tooltip" side="top">
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      class="control-btn dictation-btn rounded-lg text-muted-foreground [&_svg]:size-[18px]"
      :class="{ 'is-recording bg-destructive/10 text-destructive hover:bg-destructive/15 hover:text-destructive animate-pulse motion-reduce:animate-none': recording }"
      :disabled="disabled || transcribing"
      :aria-label="tooltip"
      :aria-pressed="recording"
      @click="toggle"
    >
      <Spinner v-if="transcribing" />
      <Square v-else-if="recording" class="fill-current" />
      <Mic v-else />
    </Button>
  </GsTooltip>
</template>

<script setup lang="ts">
import { Mic, Square } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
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
