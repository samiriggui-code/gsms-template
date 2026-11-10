<template>
  <t-tooltip v-if="status?.read_aloud" :content="tooltip">
    <t-button size="small" variant="outline" shape="round" :aria-label="tooltip" @click.stop="toggle">
      <t-icon v-if="isLoading" name="loading" />
      <ChatActionIcon v-else :name="isPlaying ? 'volume-stop' : 'volume'" />
    </t-button>
  </t-tooltip>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import ChatActionIcon from './ChatActionIcon.vue'
import { markAutoRead, speak, stopSpeaking, useVoiceStatus } from '@/composables/useVoice'
import { voiceConversationActive } from '@/composables/useVoiceConversation'

const props = defineProps<{
  // Stable id of the answer, so one answer plays at a time.
  messageKey: string
  text: string
  // The answer finished while this page watched it: read it aloud when the
  // workspace asks for automatic reading.
  live?: boolean
}>()

const { t } = useI18n()
const { status, playingKey, loadingKey } = useVoiceStatus()

const isPlaying = computed(() => playingKey.value === props.messageKey)
const isLoading = computed(() => loadingKey.value === props.messageKey)
const tooltip = computed(() => (isPlaying.value || isLoading.value ? t('voice.stopReading') : t('voice.readAloud')))

const play = async () => {
  try {
    await speak(props.messageKey, props.text)
  } catch (error: any) {
    // Autoplay can be refused by the browser before any click: stay quiet.
    if (error?.name === 'NotAllowedError') return
    MessagePlugin.error(t('voice.readFailed', { message: error?.message || '' }))
  }
}

const toggle = () => {
  if (isPlaying.value || isLoading.value) {
    stopSpeaking()
    return
  }
  if (!props.text.trim()) {
    MessagePlugin.warning(t('chat.emptyContentWarning'))
    return
  }
  void play()
}

const maybeAutoRead = () => {
  // The voice conversation reads its answers itself: no second voice.
  if (voiceConversationActive.value) return
  if (props.live && status.value?.auto_read && props.text.trim() && markAutoRead(props.messageKey)) void play()
}

onMounted(maybeAutoRead)
watch(() => [props.live, status.value?.auto_read], maybeAutoRead)
</script>
