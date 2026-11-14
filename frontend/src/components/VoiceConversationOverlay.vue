<template>
  <Teleport to="body">
    <!-- Paused for an approval: the overlay steps aside so the card in the
         chat can be answered by hand. Never answered by voice. -->
    <div v-if="active && paused" class="voice-pill gs-ui" role="status" data-testid="voice-conversation-paused">
      <span class="voice-pill__icon" aria-hidden="true">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round"><path d="M4 10v4M8 7v10M12 4v16M16 7v10M20 10v4" /></svg>
      </span>
      <span class="voice-pill__text">
        {{ awaitingInput ? $t('voice.conversation.pausedForApproval') : $t('voice.conversation.pausedReady') }}
      </span>
      <button type="button" class="voice-pill__resume" :disabled="awaitingInput" @click="resume">
        {{ $t('voice.conversation.resume') }}
      </button>
      <button type="button" class="voice-pill__close" :aria-label="$t('voice.conversation.end')" @click="close">
        <AppIcon name="close" size="18px" />
      </button>
    </div>

    <div v-else-if="active" class="voice-overlay gs-ui" role="dialog" aria-modal="true"
      :aria-label="$t('voice.conversation.title')" data-testid="voice-conversation-overlay"
      :data-state="machine.state" :style="{ '--voice-level': level.toFixed(3) }">
      <header class="voice-overlay__top">
        <span class="voice-overlay__title">{{ $t('voice.conversation.title') }}</span>
        <button ref="closeRef" type="button" class="voice-round voice-round--ghost"
          :aria-label="$t('voice.conversation.backToText')" @click="close">
          <AppIcon name="chevron-down" size="22px" />
        </button>
      </header>

      <main class="voice-overlay__stage">
        <template v-if="machine.state === 'error'">
          <div class="voice-error" role="alert">
            <AppIcon :name="errorIcon" size="40px" class="voice-error__icon" />
            <p class="voice-error__title">{{ errorMessage }}</p>
            <p v-if="errorDetail" class="voice-error__detail">{{ errorDetail }}</p>
            <div class="voice-error__actions">
              <Button v-if="canRetry" class="rounded-full" @click="tapOrb">
                {{ $t('voice.conversation.retry') }}
              </Button>
              <Button variant="outline" class="rounded-full" @click="close">
                {{ $t('voice.conversation.backToText') }}
              </Button>
            </div>
          </div>
        </template>
        <template v-else>
          <!-- ElevenLabs UI orb (components/elevenlabs): reacts to the microphone while
               listening and to the voice while speaking, in the theme colours. -->
          <button type="button" class="voice-orb" :class="`is-${machine.state}`" :aria-label="orbLabel"
            data-testid="voice-conversation-orb" @click="tapOrb">
            <span class="voice-orb__halo" aria-hidden="true"></span>
            <Orb class="voice-orb__canvas" :colors="orbColors" :agent-state="orbState" volume-mode="manual"
              :manual-input="machine.state === 'listening' ? level : 0"
              :manual-output="machine.state === 'speaking' ? level : 0" />
          </button>
          <ShimmeringText v-if="orbState === 'thinking'" :text="statusLabel" class="voice-overlay__status"
            aria-live="polite" />
          <p v-else class="voice-overlay__status" aria-live="polite">{{ statusLabel }}</p>
          <p class="voice-overlay__hint">{{ hintLabel }}</p>
          <p v-if="caption" class="voice-overlay__caption">{{ caption }}</p>
        </template>
      </main>

      <footer class="voice-overlay__bottom">
        <button type="button" class="voice-round" :class="{ 'is-on': muted }"
          :aria-pressed="muted" :aria-label="muted ? $t('voice.conversation.unmute') : $t('voice.conversation.mute')"
          :disabled="machine.state === 'error'" @click="toggleMute">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"
            stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="9" y="3" width="6" height="11" rx="3" />
            <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
            <path v-if="muted" d="M3 3l18 18" />
          </svg>
        </button>
        <button type="button" class="voice-round voice-round--end" :aria-label="$t('voice.conversation.end')"
          data-testid="voice-conversation-end" @click="close">
          <AppIcon name="close" size="24px" />
        </button>
      </footer>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Orb, type AgentState } from '@/components/elevenlabs/orb'
import { ShimmeringText } from '@/components/elevenlabs/shimmering-text'
import { Button } from '@/components/ui/button'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useVoiceConversation, type VoiceScope } from '@/composables/useVoiceConversation'

const props = withDefaults(defineProps<{ scope?: VoiceScope }>(), { scope: 'page' })
const { t } = useI18n()
const {
  active: voiceActive, scope: voiceScope, machine, muted, level, caption, errorDetail, pendingAnswer, awaitingInput,
  close, tapOrb, toggleMute, resume,
} = useVoiceConversation()
// Only the chat whose button was pressed shows the voice screen.
const active = computed(() => voiceActive.value && voiceScope.value === props.scope)

// Orb state, from the voice controller state.
const orbState = computed<AgentState>(() => {
  switch (machine.value.state) {
    case 'listening': return 'listening'
    case 'transcribing':
    case 'thinking': return 'thinking'
    case 'speaking': return 'talking'
    default: return null
  }
})

// The orb is drawn with WebGL and needs plain colours: read the theme's main colour
// (any CSS colour, oklch included) through a canvas and derive a lighter shade.
function cssColorToHex(color: string, fallback: string): string {
  try {
    const ctx = document.createElement('canvas').getContext('2d')
    if (!ctx || !color) return fallback
    ctx.fillStyle = fallback
    ctx.fillStyle = color
    ctx.fillRect(0, 0, 1, 1)
    const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data
    return `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`
  } catch {
    return fallback
  }
}
const orbColors = ref<[string, string]>(['#c96442', '#ecc9bd'])
function readOrbColors() {
  const root = getComputedStyle(document.documentElement)
  const primary = root.getPropertyValue('--td-brand-color').trim() || root.getPropertyValue('--primary').trim()
  const base = cssColorToHex(primary, '#c96442')
  orbColors.value = [base, cssColorToHex(`color-mix(in srgb, ${base} 60%, white)`, '#e39b81')]
}
const closeRef = ref<HTMLButtonElement | null>(null)
const paused = computed(() => machine.value.state === 'paused')

const statusLabel = computed(() => {
  switch (machine.value.state) {
    case 'listening': return t('voice.conversation.listening')
    case 'transcribing':
    case 'thinking': return t('voice.conversation.thinking')
    case 'speaking': return t('voice.conversation.speaking')
    default:
      if (muted.value) return t('voice.conversation.muted')
      return pendingAnswer.value ? t('voice.conversation.tapToHear') : t('voice.conversation.tapToTalk')
  }
})

const hintLabel = computed(() => {
  switch (machine.value.state) {
    case 'listening': return t('voice.conversation.hintListening')
    case 'transcribing':
    case 'thinking': return t('voice.conversation.hintThinking')
    case 'speaking': return t('voice.conversation.hintSpeaking')
    default: return muted.value ? t('voice.conversation.hintMuted') : ''
  }
})

const orbLabel = computed(() => {
  if (machine.value.state === 'speaking') return t('voice.conversation.interrupt')
  if (machine.value.state === 'listening') return t('voice.conversation.sendNow')
  return statusLabel.value
})

const errorMessage = computed(() => {
  switch (machine.value.error) {
    case 'micDenied': return t('voice.conversation.errors.micDenied')
    case 'micUnsupported': return t('voice.conversation.errors.micUnsupported')
    case 'offline': return t('voice.conversation.errors.offline')
    case 'voiceUnavailable': return t('voice.conversation.errors.voiceUnavailable')
    case 'transcribeFailed': return t('voice.conversation.errors.transcribeFailed')
    case 'speakFailed': return t('voice.conversation.errors.speakFailed')
    case 'sendFailed': return t('voice.conversation.errors.sendFailed')
    default: return ''
  }
})

const errorIcon = computed(() => {
  switch (machine.value.error) {
    case 'micDenied':
    case 'micUnsupported': return 'microphone'
    case 'offline': return 'wifi-off'
    default: return 'error-circle'
  }
})

// Retrying cannot bring a missing model or a refused send back.
const canRetry = computed(() => machine.value.error !== 'voiceUnavailable' && machine.value.error !== 'sendFailed')

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && active.value && !paused.value) {
    event.preventDefault()
    close()
  }
}

watch(
  () => active.value && !paused.value,
  async (shown) => {
    if (!shown) return
    readOrbColors()
    await nextTick()
    closeRef.value?.focus({ preventScroll: true })
  },
)

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<style lang="less" scoped>
.voice-overlay {
  --voice-level: 0;
  --voice-accent: var(--app-source-highlight);
  position: fixed;
  inset: 0;
  z-index: var(--z-drawer);
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  min-height: 100vh;
  min-height: calc(100dvh / var(--app-zoom, 1));
  padding:
    max(var(--app-space-3), env(safe-area-inset-top))
    max(var(--app-space-4), env(safe-area-inset-right))
    max(var(--app-space-6), env(safe-area-inset-bottom))
    max(var(--app-space-4), env(safe-area-inset-left));
  color: var(--td-text-color-primary);
  background:
    radial-gradient(circle at 50% 42%, color-mix(in srgb, var(--voice-accent) 16%, transparent), transparent 60%),
    var(--td-bg-color-container);
  overflow: hidden;
  overscroll-behavior: contain;
  animation: voice-overlay-in var(--app-motion-slow) ease-out;
}

.voice-overlay__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-space-3);
  min-height: 44px;
}

.voice-overlay__title {
  font-size: var(--app-text-lg);
  font-weight: 600;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.voice-overlay__stage {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--app-space-3);
  text-align: center;
  padding: var(--app-space-4) 0;
}

.voice-overlay__status {
  margin: var(--app-space-4) 0 0;
  font-size: var(--app-text-3xl);
  font-weight: 600;
}

.voice-overlay__hint {
  margin: 0;
  min-height: 1.5em;
  max-width: 34ch;
  font-size: var(--app-text-base);
  color: var(--td-text-color-secondary);
}

.voice-overlay__caption {
  margin: var(--app-space-2) 0 0;
  max-width: min(560px, 100%);
  font-size: var(--app-text-xl);
  line-height: 1.5;
  color: var(--td-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}

/* The orb grows with the microphone level while listening and with the
   voice while speaking (--voice-level, 0..1, set by the controller). */
.voice-orb {
  position: relative;
  width: min(56vw, 240px);
  aspect-ratio: 1;
  flex-shrink: 0;
  border: 0;
  padding: 0;
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;

  &:focus-visible {
    outline: 3px solid var(--td-brand-color);
    outline-offset: 6px;
  }
}

.voice-orb__canvas,
.voice-orb__halo {
  position: absolute;
  inset: 0;
  border-radius: 50%;
}

/* Soft glow behind the orb, stronger with the voice level. */
.voice-orb__halo {
  background: radial-gradient(circle, color-mix(in srgb, var(--td-brand-color) 22%, transparent), transparent 70%);
  transform: scale(calc(1.05 + 0.3 * var(--voice-level)));
  transition: transform var(--app-motion-instant) linear;
}

.voice-orb.is-idle .voice-orb__canvas {
  opacity: 0.85;
}

.voice-overlay__bottom {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--app-space-8);
  padding-top: var(--app-space-3);
}

.voice-round {
  width: 56px;
  height: 56px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--td-component-border);
  border-radius: 50%;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-primary);
  cursor: pointer;
  transition: background var(--app-motion-fast), color var(--app-motion-fast);

  &:hover:not(:disabled) { background: var(--td-bg-color-secondarycontainer-hover); }
  &:focus-visible { outline: 2px solid var(--td-brand-color); outline-offset: 3px; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }

  &.is-on {
    color: var(--td-error-color);
    background: var(--td-error-color-1);
    border-color: var(--td-error-color-3);
  }
}

.voice-round--ghost {
  width: 44px;
  height: 44px;
  border-color: transparent;
  background: transparent;
}

.voice-round--end {
  color: var(--td-text-color-anti);
  background: var(--td-error-color);
  border-color: var(--td-error-color);

  &:hover:not(:disabled) { background: var(--td-error-color-active); }
}

.voice-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--app-space-3);
  max-width: 420px;
}

.voice-error__icon { color: var(--td-error-color); }

.voice-error__title {
  margin: 0;
  font-size: var(--app-text-2xl);
  font-weight: 600;
  line-height: 1.4;
}

.voice-error__detail {
  margin: 0;
  font-size: var(--app-text-base);
  color: var(--td-text-color-secondary);
  overflow-wrap: anywhere;
}

.voice-error__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--app-space-3);
  margin-top: var(--app-space-2);
}

/* Paused pill: sits under the chat header, above nothing the approval card
   needs. */
.voice-pill {
  position: fixed;
  z-index: var(--z-drawer);
  top: calc(env(safe-area-inset-top) + 56px);
  left: 50%;
  transform: translateX(-50%);
  width: min(460px, calc(100vw - 32px));
  box-sizing: border-box;
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
  padding: var(--app-space-2) var(--app-space-2) var(--app-space-2) var(--app-space-3);
  border: 1px solid color-mix(in srgb, var(--app-source-highlight) 50%, var(--td-component-border));
  border-radius: var(--app-radius-pill);
  background: var(--td-bg-color-container);
  box-shadow: var(--td-shadow-2);
  color: var(--td-text-color-primary);
}

.voice-pill__icon {
  display: inline-flex;
  color: var(--app-source-highlight);
  flex-shrink: 0;
}

.voice-pill__text {
  flex: 1;
  min-width: 0;
  font-size: var(--app-text-md);
  line-height: 1.35;
}

.voice-pill__resume {
  flex-shrink: 0;
  min-height: 36px;
  padding: 0 var(--app-space-3);
  border: 0;
  border-radius: var(--app-radius-pill);
  background: var(--td-brand-color);
  color: var(--td-text-color-anti);
  font: inherit;
  font-size: var(--app-text-md);
  font-weight: 600;
  cursor: pointer;

  &:disabled {
    background: var(--td-bg-color-component);
    color: var(--td-text-color-placeholder);
    cursor: not-allowed;
  }
}

.voice-pill__close {
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: var(--td-text-color-secondary);
  cursor: pointer;

  &:hover { background: var(--td-bg-color-secondarycontainer-hover); }
}

@media (max-width: 480px) {
  .voice-overlay__status { font-size: var(--app-text-4xl); }
  .voice-overlay__caption { font-size: var(--app-text-lg); }
  .voice-overlay__bottom { gap: var(--app-space-10); }
  .voice-orb { width: min(62vw, 240px); }
}

@media (max-height: 560px) {
  .voice-orb { width: min(36vh, 200px); }
  .voice-overlay__stage { gap: var(--app-space-2); padding: var(--app-space-2) 0; }
  .voice-overlay__caption { -webkit-line-clamp: 2; }
}

@keyframes voice-overlay-in {
  from { opacity: 0; transform: translateY(12px); }
  to { opacity: 1; transform: none; }
}

@media (prefers-reduced-motion: reduce) {
  .voice-overlay { animation: none; }
}
</style>
