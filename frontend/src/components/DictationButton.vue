<template>
  <GsTooltip v-if="status?.dictation && !recording" class="gs-ui" :content="tooltip" side="top">
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      class="control-btn dictation-btn rounded-full text-muted-foreground [&_svg]:size-[18px]"
      :disabled="disabled || transcribing"
      :aria-label="tooltip"
      :aria-pressed="recording"
      @click="toggle"
    >
      <Spinner v-if="transcribing" />
      <Mic v-else />
    </Button>
  </GsTooltip>
  <!-- Pendant la dictée, la barre d'outils laisse place à l'onde, comme dans l'app Claude :
       annuler à gauche, onde et durée au milieu, valider à droite (le texte va dans la zone de saisie). -->
  <div
    v-if="status?.dictation && recording"
    class="dictation-bar gs-ui absolute inset-0 z-20 flex items-center gap-2 rounded-full bg-card px-1 animate-in fade-in duration-150 motion-reduce:animate-none"
    role="group"
    :aria-label="t('voice.stopDictation')"
  >
    <Button type="button" variant="ghost" size="icon-sm" class="shrink-0 rounded-full text-muted-foreground" :aria-label="t('common.cancel')" :title="t('common.cancel')" @click="cancel">
      <X />
    </Button>
    <!-- Onde ElevenLabs UI (canvas) nourrie par le niveau du micro de la dictée : pas de second flux micro. -->
    <Waveform
      class="dictation-wave min-w-0 flex-1"
      :data="waveData"
      :height="32"
      :bar-width="3"
      :bar-gap="2"
      :bar-height="3"
      :bar-radius="1.5"
      :fade-width="20"
      :bar-color="waveColor[0]"
      aria-hidden="true"
    />
    <span class="shrink-0 text-xs tabular-nums text-muted-foreground">{{ clock }}</span>
    <Button type="button" size="icon-sm" class="shrink-0 rounded-full" :aria-label="t('voice.stopDictation')" :title="t('voice.stopDictation')" @click="stop">
      <Check />
    </Button>
  </div>
</template>

<script setup lang="ts">
import { Check, Mic, X } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import Waveform from '@/components/elevenlabs/waveform/Waveform.vue'
import { useThemeColors } from '@/lib/useThemeColors'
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
const { recording, transcribing, levels, elapsed, start, stop, cancel } = useDictation((text) => emit('text', text), onError)

// 48 derniers niveaux du micro (0..1), les plus récents à droite.
const SAMPLE_COUNT = 48
const waveData = computed(() => {
  const recent = levels.value.slice(-SAMPLE_COUNT)
  return [...Array(SAMPLE_COUNT - recent.length).fill(0), ...recent]
})
const waveColor = useThemeColors(['var(--foreground)'])
const clock = computed(() => {
  const s = elapsed.value
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
})

const tooltip = computed(() => {
  if (transcribing.value) return t('voice.transcribing')
  return recording.value ? t('voice.stopDictation') : t('voice.dictate')
})

const toggle = () => {
  if (recording.value) stop()
  else void start()
}
</script>
