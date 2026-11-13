<template>
  <Sheet :open="visible" @update:open="(v) => { if (!v) emit('update:visible', false) }">
    <SheetContent side="right" class="embed-preview-drawer gs-ui w-full gap-0 p-0 sm:max-w-[720px]">
    <SheetHeader class="border-b">
      <SheetTitle>{{ title || $t('embedPublish.preview') }}</SheetTitle>
      <SheetDescription class="sr-only">{{ title || $t('embedPublish.preview') }}</SheetDescription>
    </SheetHeader>
    <div class="embed-preview-drawer__body">
    <div class="preview-body">
      <template v-if="mode === 'iframe'">
        <p class="preview-hint">{{ $t('embedPublish.previewIframeHint') }}</p>
        <div class="device-frame">
          <div class="device-frame__chrome">
            <span class="device-frame__dot" />
            <span class="device-frame__dot" />
            <span class="device-frame__dot" />
            <span class="device-frame__url">{{ previewUrlLabel }}</span>
          </div>
          <div class="device-frame__screen">
            <Spinner v-if="!iframeSrc || !iframeReady" />
            <iframe v-else :key="iframeSrc" :src="iframeSrc" class="preview-iframe" allow="clipboard-write" />
          </div>
        </div>
      </template>

      <template v-else>
        <p class="preview-hint">{{ $t('embedPublish.previewWidgetHint') }}</p>
        <div class="widget-shell" :class="`pos-${position}`">
          <div class="widget-mock-page">
            <div class="widget-mock-page__title">{{ $t('embedPublish.previewMockPage') }}</div>
            <div class="widget-mock-page__line" />
            <div class="widget-mock-page__line widget-mock-page__line--short" />
          </div>
          <button type="button" class="widget-launcher" :style="{ background: primaryColor || 'var(--td-brand-color)' }"
            :aria-label="widgetOpen ? $t('common.close') : $t('embedPublish.preview')"
            @click="widgetOpen = !widgetOpen">
            <AppIcon :name="widgetOpen ? 'close' : 'chat'" />
          </button>
          <transition name="widget-panel">
            <div v-show="widgetOpen" class="widget-panel">
              <iframe v-if="iframeSrc && iframeReady" :key="`widget-${iframeSrc}`" :src="iframeSrc"
                class="preview-iframe" :title="title || $t('embedPublish.preview')" allow="clipboard-write" />
            </div>
          </transition>
        </div>
      </template>
    </div>
    </div>
    </SheetContent>
  </Sheet>
</template>

<script setup lang="ts">
import { Spinner } from '@/components/ui/spinner'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, nextTick, ref, watch } from 'vue'
import { buildEmbedURL, type WidgetPosition } from '@/api/embed'

const props = defineProps<{
  visible: boolean
  channelId: string
  token: string
  mode?: 'iframe' | 'widget'
  title?: string
  primaryColor?: string
  position?: WidgetPosition
  /**
   * Bumped by the parent every time a preview is (re)opened. Folded into the
   * iframe URL so the embed page fully reloads and re-fetches the latest saved
   * config — otherwise re-previewing after an edit shows stale content until a
   * full page refresh.
   */
  refreshKey?: number
  /** Channel default locale — passed in the iframe URL so the first paint uses the right language. */
  locale?: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const mode = computed(() => props.mode || 'iframe')
const widgetOpen = ref(true)
/** Defer iframe until the drawer has laid out — avoids embed autosize measuring a 0-size frame. */
const iframeReady = ref(false)

const iframeSrc = computed(() => {
  if (!props.channelId || !props.token) return ''
  return buildEmbedURL(props.channelId, props.token, {
    locale: props.locale,
    refreshKey: props.refreshKey,
  })
})

const previewUrlLabel = computed(() => {
  if (!props.channelId) return ''
  try {
    return new URL(buildEmbedURL(props.channelId)).pathname
  } catch {
    return `/embed/${props.channelId}`
  }
})

watch(() => props.visible, async (open) => {
  if (open) {
    widgetOpen.value = true
    iframeReady.value = false
    await nextTick()
    iframeReady.value = true
  } else {
    iframeReady.value = false
  }
}, { immediate: true })
</script>

<style scoped lang="less">
.preview-body {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 14px;
}

.preview-hint {
  flex-shrink: 0;
  margin: 0;
  padding: 10px 12px;
  border-radius: var(--app-radius-md);
  font-size: var(--app-text-md);
  line-height: 1.55;
  color: var(--td-text-color-secondary);
  background: var(--td-bg-color-secondarycontainer);
  border: 1px solid var(--td-component-stroke);
}

.device-frame {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-xl);
  overflow: hidden;
  background: var(--td-bg-color-container);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.06);

  &__chrome {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 10px 14px;
    background: var(--td-bg-color-secondarycontainer);
    border-bottom: 1px solid var(--td-component-stroke);
  }

  &__dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--td-component-stroke);

    &:nth-child(1) {
      background: #ff5f57;
    }

    &:nth-child(2) {
      background: #febc2e;
    }

    &:nth-child(3) {
      background: #28c840;
    }
  }

  &__url {
    flex: 1;
    margin-left: 8px;
    padding: 4px 10px;
    border-radius: var(--app-radius-sm);
    font-size: var(--app-text-sm);
    color: var(--td-text-color-placeholder);
    background: var(--td-bg-color-container);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__screen {
    flex: 1;
    min-height: 420px;
    background: #f5f7fa;
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.preview-iframe {
  width: 100%;
  height: 100%;
  border: none;
  background: #fff;
  display: block;
}

.widget-shell {
  position: relative;
  flex: 1;
  min-height: 480px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-xl);
  overflow: hidden;
  background: linear-gradient(180deg, #f8fafc 0%, #eef2f7 100%);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.06);
}

.widget-mock-page {
  padding: 28px 32px;

  &__title {
    font-size: var(--app-text-base);
    font-weight: 600;
    color: var(--td-text-color-placeholder);
    margin-bottom: 16px;
  }

  &__line {
    height: 10px;
    border-radius: 5px;
    background: rgba(0, 0, 0, 0.06);
    margin-bottom: 10px;
    max-width: 72%;

    &--short {
      max-width: 48%;
    }
  }
}

.widget-launcher {
  position: absolute;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border: none;
  border-radius: 50%;
  color: #fff;
  font-size: var(--app-text-3xl);
  cursor: pointer;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.18);
  z-index: 3;
  transition: transform var(--app-motion-fast) ease;

  &:hover {
    transform: scale(1.04);
  }
}

.widget-panel {
  position: absolute;
  width: 380px;
  max-width: calc(100% - 32px);
  height: 500px;
  max-height: calc(100% - 88px);
  border-radius: var(--app-radius-xl);
  overflow: hidden;
  background: #fff;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.18);
  z-index: 2;
  border: 1px solid var(--td-component-stroke);
}

.widget-panel-enter-active,
.widget-panel-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.widget-panel-enter-from,
.widget-panel-leave-to {
  opacity: 0;
  transform: translateY(8px) scale(0.98);
}

.pos-bottom-right {
  .widget-launcher {
    right: 20px;
    bottom: 20px;
  }

  .widget-panel {
    right: 20px;
    bottom: 80px;
  }
}

.pos-bottom-left {
  .widget-launcher {
    left: 20px;
    bottom: 20px;
  }

  .widget-panel {
    left: 20px;
    bottom: 80px;
  }
}

.pos-top-right {
  .widget-launcher {
    right: 20px;
    top: 20px;
  }

  .widget-panel {
    right: 20px;
    top: 80px;
  }
}

.pos-top-left {
  .widget-launcher {
    left: 20px;
    top: 20px;
  }

  .widget-panel {
    left: 20px;
    top: 80px;
  }
}
</style>

<!--
  Non scopé : le corps du tiroir (téléporté) devient une colonne pleine hauteur, pour que le cadre d'appareil
  ou la bulle remplissent l'espace disponible.
-->
<style lang="less">
.embed-preview-drawer {
  .embed-preview-drawer__body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    padding: 16px 18px;
  }
}
</style>
