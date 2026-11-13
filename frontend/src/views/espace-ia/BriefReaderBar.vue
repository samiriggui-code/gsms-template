<template>
  <Teleport to="body">
    <Transition name="brief-bar">
      <section v-if="state !== 'idle'" class="brief-bar" role="region" :aria-label="t('espaceIa.briefs.barLabel')">
        <span class="brief-bar__icon" :class="`is-${state}`" aria-hidden="true">
          <AppIcon :name="state === 'loading' ? 'loading' : state === 'error' ? 'error-circle' : 'sound'" :size="18" />
        </span>
        <span class="brief-bar__text">
          <span class="brief-bar__status" aria-live="polite">{{ statusText }}</span>
          <span class="brief-bar__title">{{ title }}</span>
        </span>
        <span class="brief-bar__actions">
          <button v-if="state === 'blocked'" type="button" class="brief-bar__primary" @click="resumeBrief">
            <AppIcon name="play-circle" :size="16" aria-hidden="true" />{{ t('espaceIa.briefs.listenNow') }}
          </button>
          <button v-else-if="state === 'playing'" type="button" class="brief-bar__btn"
            :aria-label="t('espaceIa.briefs.pause')" :title="t('espaceIa.briefs.pause')" @click="pauseBrief">
            <AppIcon name="pause-circle" :size="20" />
          </button>
          <button v-else-if="state === 'paused'" type="button" class="brief-bar__btn"
            :aria-label="t('espaceIa.briefs.resume')" :title="t('espaceIa.briefs.resume')" @click="resumeBrief">
            <AppIcon name="play-circle" :size="20" />
          </button>
          <button type="button" class="brief-bar__btn"
            :aria-label="t('espaceIa.briefs.stop')" :title="t('espaceIa.briefs.stop')" @click="stopBrief">
            <AppIcon :name="state === 'error' ? 'close' : 'stop-circle'" :size="20" />
          </button>
        </span>
      </section>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAssistantStore } from '@/stores/assistant'
import { pauseBrief, resumeBrief, stopBrief, useBriefReader } from './useBriefReader'

const { t } = useI18n()
const assistant = useAssistantStore()
const { state, title, errorCode } = useBriefReader()

const name = computed(() => assistant.displayName || t('espaceIa.briefs.defaultName'))

const statusText = computed(() => {
  switch (state.value) {
    case 'loading': return t('espaceIa.briefs.preparing', { name: name.value })
    case 'playing': return t('espaceIa.briefs.reading', { name: name.value })
    case 'paused': return t('espaceIa.briefs.paused')
    case 'blocked': return t('espaceIa.briefs.blocked')
    case 'error': return errorCode.value === 'empty' ? t('espaceIa.briefs.empty') : t('espaceIa.briefs.failed')
    default: return ''
  }
})

onBeforeUnmount(stopBrief)
</script>

<style scoped lang="less">
.brief-bar {
  position: fixed;
  left: 50%;
  top: calc(12px + env(safe-area-inset-top, 0px));
  z-index: 2600;
  display: flex;
  align-items: center;
  gap: 10px;
  box-sizing: border-box;
  width: min(460px, calc(100vw - 32px));
  padding: 10px 10px 10px 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-xl);
  background: var(--td-bg-color-container);
  color: var(--td-text-color-primary);
  box-shadow: 0 6px 24px rgb(0 0 0 / 12%);
  transform: translateX(-50%);
}
.brief-bar__icon {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
  &.is-error { background: var(--td-error-color-light); color: var(--td-error-color); }
  &.is-playing { animation: brief-pulse 1.6s ease-in-out infinite; }
}
.brief-bar__text { display: flex; flex: 1; flex-direction: column; min-width: 0; }
.brief-bar__status { color: var(--td-text-color-secondary); font-size: var(--app-text-xs); line-height: 1.4; }
.brief-bar__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--app-text-sm);
  font-weight: 600;
  line-height: 1.4;
}
.brief-bar__actions { display: flex; flex-shrink: 0; align-items: center; gap: 4px; }
.brief-bar__btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: var(--td-text-color-primary);
  cursor: pointer;
  &:hover { background: var(--td-bg-color-container-hover); }
}
.brief-bar__primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 0 12px;
  border: 0;
  border-radius: var(--app-radius-pill);
  background: var(--td-brand-color);
  color: var(--td-text-color-anti);
  font: inherit;
  font-size: var(--app-text-sm);
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
}
.brief-bar button:focus-visible { outline: 2px solid var(--td-brand-color-focus); outline-offset: 2px; }
.brief-bar-enter-active, .brief-bar-leave-active { transition: opacity var(--app-motion-base) ease, transform var(--app-motion-base) ease; }
.brief-bar-enter-from, .brief-bar-leave-to { opacity: 0; transform: translate(-50%, -8px); }
// Sous l'en-tête mobile (menu et marque).
@media (max-width: 768px) {
  .brief-bar { top: calc(64px + env(safe-area-inset-top, 0px)); }
}
@keyframes brief-pulse { 50% { box-shadow: 0 0 0 6px var(--td-brand-color-light); } }
@media (prefers-reduced-motion: reduce) {
  .brief-bar__icon.is-playing { animation: none; }
}
</style>
