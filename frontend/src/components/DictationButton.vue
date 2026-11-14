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
    <div class="flex h-8 min-w-0 flex-1 items-center justify-center gap-[3px] overflow-hidden" aria-hidden="true">
      <span
        v-for="(bar, i) in bars"
        :key="i"
        class="w-[3px] shrink-0 rounded-full bg-foreground/70 transition-[height] duration-100 motion-reduce:transition-none"
        :style="{ height: `${bar}px` }"
      />
    </div>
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

// 48 barres, les plus récentes à droite ; hauteur 3 à 28 px selon le niveau du micro.
const BAR_COUNT = 48
const bars = computed(() => {
  const recent = levels.value.slice(-BAR_COUNT)
  const padded = [...Array(BAR_COUNT - recent.length).fill(0), ...recent]
  return padded.map((level) => Math.round(3 + level * 25))
})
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
