<!-- Rond plein avec une onde, comme le bouton « mode vocal » des applications de discussion. -->
<template>
  <GsTooltip v-if="available" class="gs-ui" :content="$t('voice.conversation.open')" side="top">
    <Button
      type="button"
      size="icon-sm"
      class="voice-conversation-btn rounded-full [&_svg]:size-[18px]"
      :class="{ 'is-active ring-3 ring-ring/40': active }"
      :disabled="disabled"
      :aria-label="$t('voice.conversation.open')"
      :aria-pressed="active"
      data-testid="voice-conversation-open"
      @click="open(scope)"
    >
      <AudioLines />
    </Button>
  </GsTooltip>
</template>

<script setup lang="ts">
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { AudioLines } from '@lucide/vue'
import { Button } from '@/components/ui/button'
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
