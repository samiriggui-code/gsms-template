<template>
  <!-- Dans le panneau d'Ève, la conversation vocale reste dans le panneau ; ailleurs elle couvre la page. -->
  <Teleport defer :to="inPanel ? '.assistant-panel' : 'body'">
    <!-- Paused for an approval: the overlay steps aside so the card in the
         chat can be answered by hand. Never answered by voice. -->
    <div v-if="active && paused" :class="['voice-pill gs-ui', { 'is-panel': inPanel }]" role="status" data-testid="voice-conversation-paused">
      <span class="voice-pill__icon" aria-hidden="true"><AudioLines class="size-4" /></span>
      <span class="voice-pill__text">
        {{ awaitingInput ? $t('voice.conversation.pausedForApproval') : $t('voice.conversation.pausedReady') }}
      </span>
      <Button class="h-9 shrink-0 rounded-full px-3 font-semibold disabled:bg-muted disabled:text-muted-foreground disabled:opacity-100"
        :disabled="awaitingInput" @click="resume">
        {{ $t('voice.conversation.resume') }}
      </Button>
      <Button variant="ghost" size="icon" class="shrink-0 rounded-full text-muted-foreground" :aria-label="$t('voice.conversation.end')" @click="close">
        <X class="size-[18px]" />
      </Button>
    </div>

    <div v-else-if="active" :class="['voice-overlay gs-ui', { 'is-panel': inPanel }]" role="dialog" aria-modal="true"
      :aria-label="$t('voice.conversation.title')" data-testid="voice-conversation-overlay"
      :data-state="machine.state" :style="{ '--voice-level': level.toFixed(3) }">
      <header class="voice-overlay__top">
        <span class="voice-overlay__title">{{ $t('voice.conversation.title') }}</span>
        <!-- Boutons ronds : Button shadcn, taille et couleurs gardées par .voice-round (cibles tactiles ≥ 44 px). -->
        <Button ref="closeRef" variant="ghost" size="icon" class="voice-round voice-round--ghost"
          :aria-label="$t('voice.conversation.backToText')" @click="close">
          <ChevronDown class="size-[22px]" />
        </Button>
      </header>

      <main class="voice-overlay__stage">
        <template v-if="machine.state === 'error'">
          <div class="voice-error" role="alert">
            <component :is="errorIcon" class="voice-error__icon size-10" />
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
          <!-- Orbe ElevenLabs UI (WebGL), aux couleurs du thème ; elle écoute, réfléchit et parle
               selon l'état de la conversation. Sans WebGL, un disque dégradé en jetons la remplace. -->
          <!-- Orbe natif gardé : grand bouton visuel (WebGL), aucun équivalent shadcn. -->
          <button type="button" class="voice-orb" :class="`is-${machine.state}`" :aria-label="orbLabel"
            data-testid="voice-conversation-orb" @click="tapOrb">
            <span class="voice-orb__ring" aria-hidden="true"></span>
            <Orb v-if="webgl" class="voice-orb__canvas" :colors="orbColors" :agent-state="orbState"
              volume-mode="manual" :manual-input="orbInput" :manual-output="orbOutput" :seed="7" />
            <span v-else class="voice-orb__core" aria-hidden="true"></span>
          </button>
          <p class="voice-overlay__status" aria-live="polite">{{ statusLabel }}</p>
          <p class="voice-overlay__hint">{{ hintLabel }}</p>
          <p v-if="caption" class="voice-overlay__caption">{{ caption }}</p>
        </template>
      </main>

      <footer class="voice-overlay__bottom">
        <Button variant="outline" size="icon" class="voice-round" :class="{ 'is-on': muted }"
          :aria-pressed="muted" :aria-label="muted ? $t('voice.conversation.unmute') : $t('voice.conversation.mute')"
          :disabled="machine.state === 'error'" @click="toggleMute">
          <MicOff v-if="muted" class="size-[22px]" aria-hidden="true" />
          <Mic v-else class="size-[22px]" aria-hidden="true" />
        </Button>
        <Button variant="destructive" size="icon" class="voice-round voice-round--end" :aria-label="$t('voice.conversation.end')"
          data-testid="voice-conversation-end" @click="close">
          <X class="size-6" />
        </Button>
      </footer>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { AudioLines, ChevronDown, CircleAlert, Mic, MicOff, WifiOff, X } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useThemeColors } from '@/lib/useThemeColors'
import { useI18n } from 'vue-i18n'
import { useVoiceConversation, type VoiceScope } from '@/composables/useVoiceConversation'

const props = withDefaults(defineProps<{ scope?: VoiceScope }>(), { scope: 'page' })
// Dans le panneau d'Ève, la conversation vocale reste dans le panneau ; s'il n'y en a pas (autre usage intégré), elle
// couvre la page comme avant.

const { t } = useI18n()
const {
  active: voiceActive, scope: voiceScope, machine, muted, level, caption, errorDetail, pendingAnswer, awaitingInput,
  close, tapOrb, toggleMute, resume,
} = useVoiceConversation()
// Only the chat whose button was pressed shows the voice screen.
const active = computed(() => voiceActive.value && voiceScope.value === props.scope)
// Recalculé quand la conversation démarre (active), une fois le panneau affiché.
const inPanel = computed(() => active.value && props.scope === 'panel' && typeof document !== 'undefined' && !!document.querySelector('.assistant-panel'))

// L'orbe (three.js) n'est chargée qu'à l'ouverture de la conversation vocale.
const Orb = defineAsyncComponent(() => import('@/components/elevenlabs/orb/Orb.vue'))
const webgl = (() => {
  try {
    const canvas = document.createElement('canvas')
    return !!(canvas.getContext('webgl2') || canvas.getContext('webgl'))
  } catch {
    return false
  }
})()
// Deux teintes tirées du thème actif : la couleur principale et un mélange plus clair.
const themeColors = useThemeColors([
  'var(--primary)',
  'color-mix(in oklab, var(--primary) 60%, var(--background))',
])
const orbColors = computed(() => [themeColors.value[0], themeColors.value[1]] as [string, string])
const orbState = computed(() => {
  switch (machine.value.state) {
    case 'listening': return 'listening'
    case 'transcribing':
    case 'thinking': return 'thinking'
    case 'speaking': return 'talking'
    default: return null
  }
})
const orbInput = computed(() => (machine.value.state === 'listening' ? Math.min(1, level.value * 1.4) : 0))
const orbOutput = computed(() => (machine.value.state === 'speaking' ? Math.min(1, level.value * 1.4) : 0))
const closeRef = ref<InstanceType<typeof Button> | null>(null)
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
    case 'micUnsupported': return MicOff
    case 'offline': return WifiOff
    default: return CircleAlert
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
    await nextTick()
    const closeButton = closeRef.value?.$el as HTMLButtonElement | undefined
    closeButton?.focus({ preventScroll: true })
  },
)

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<style lang="less" scoped>
.voice-overlay {
  --voice-level: 0;
  --voice-accent: var(--primary);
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
  color: var(--foreground);
  background:
    radial-gradient(circle at 50% 42%, color-mix(in oklab, var(--voice-accent) 10%, transparent), transparent 60%),
    var(--background);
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
  color: var(--muted-foreground);
}

.voice-overlay__caption {
  margin: var(--app-space-2) 0 0;
  max-width: min(560px, 100%);
  font-size: var(--app-text-xl);
  line-height: 1.5;
  color: var(--muted-foreground);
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
    outline: 3px solid var(--primary);
    outline-offset: 6px;
  }
}

.voice-orb__canvas,
.voice-orb__core,
.voice-orb__ring {
  position: absolute;
  inset: 0;
  border-radius: 50%;
}

.voice-orb__canvas {
  overflow: hidden;
  transform: scale(calc(0.94 + 0.06 * var(--voice-level)));
  transition: transform var(--app-motion-instant) linear;
}

/* Sans WebGL : disque dégradé aux jetons du thème. */
.voice-orb__core {
  background:
    radial-gradient(circle at 35% 30%, color-mix(in oklab, var(--primary) 45%, var(--background)), transparent 60%),
    radial-gradient(circle at 50% 50%, var(--primary), color-mix(in oklab, var(--primary) 60%, var(--foreground)));
  transform: scale(calc(0.88 + 0.12 * var(--voice-level)));
  transition: transform var(--app-motion-instant) linear;
}

/* Halo discret qui respire avec la voix. */
.voice-orb__ring {
  inset: -14px;
  border: 1px solid color-mix(in oklab, var(--primary) 30%, transparent);
  transform: scale(calc(0.96 + 0.12 * var(--voice-level)));
  opacity: calc(0.2 + 0.6 * var(--voice-level));
  transition: transform var(--app-motion-instant) linear, opacity var(--app-motion-instant) linear;
}

.voice-orb.is-idle .voice-orb__canvas,
.voice-orb.is-idle .voice-orb__core {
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
  border: 1px solid var(--border);
  border-radius: 50%;
  background: var(--card);
  color: var(--foreground);
  cursor: pointer;
  transition: background var(--app-motion-fast), color var(--app-motion-fast);

  &:hover:not(:disabled) { background: var(--accent); }
  &:focus-visible { outline: 2px solid var(--primary); outline-offset: 3px; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }

  &.is-on {
    color: var(--destructive);
    background: color-mix(in oklab, var(--destructive) 12%, transparent);
    border-color: color-mix(in oklab, var(--destructive) 40%, transparent);
  }
}

.voice-round--ghost {
  width: 44px;
  height: 44px;
  border-color: transparent;
  background: transparent;
}

.voice-round--end {
  color: var(--primary-foreground);
  background: var(--destructive);
  border-color: var(--destructive);

  &:hover:not(:disabled) { background: color-mix(in oklab, var(--destructive) 85%, var(--foreground)); }
}

.voice-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--app-space-3);
  max-width: 420px;
}

.voice-error__icon { color: var(--destructive); }

.voice-error__title {
  margin: 0;
  font-size: var(--app-text-2xl);
  font-weight: 600;
  line-height: 1.4;
}

.voice-error__detail {
  margin: 0;
  font-size: var(--app-text-base);
  color: var(--muted-foreground);
  overflow-wrap: anywhere;
}

.voice-error__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--app-space-3);
  margin-top: var(--app-space-2);
}

/* Dans le panneau d'Ève : le panneau (position: relative) borne la conversation vocale. */
.voice-overlay.is-panel {
  position: absolute;
  min-height: 0;
  height: 100%;
  z-index: 20;
  border-radius: inherit;
}
.voice-pill.is-panel {
  position: absolute;
  z-index: 20;
  width: calc(100% - 32px);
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
  border: 1px solid color-mix(in srgb, var(--primary) 50%, var(--border));
  border-radius: var(--app-radius-pill);
  background: var(--card);
  box-shadow: 0 10px 30px -10px color-mix(in oklab, var(--foreground) 25%, transparent);
  color: var(--foreground);
}

.voice-pill__icon {
  display: inline-flex;
  color: var(--primary);
  flex-shrink: 0;
}

.voice-pill__text {
  flex: 1;
  min-width: 0;
  font-size: var(--app-text-md);
  line-height: 1.35;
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
  .voice-orb__canvas,
  .voice-orb__core,
  .voice-orb__ring { transition: none; }
}
</style>
