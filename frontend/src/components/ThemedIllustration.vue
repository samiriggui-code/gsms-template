<template>
  <img
    class="themed-illustration"
    :src="src"
    :alt="alt"
    :style="{ maxWidth: width, maxHeight: height }"
    loading="lazy"
    draggable="false"
  />
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * Illustration from /media/illustrations that follows the light/dark theme.
 * Only some illustrations ship a "-dark" variant; the others are used as is.
 */
const props = withDefaults(
  defineProps<{
    name: string | number
    alt?: string
    width?: string
    height?: string
  }>(),
  { alt: '', width: '240px', height: '200px' },
)

// Illustrations that have a <n>-dark.svg counterpart.
const DARK_VARIANTS = new Set([
  '1', '2', '3', '4', '5', '10', '11', '18', '19', '20', '21', '22', '23',
  '28', '29', '30', '31', '32', '33', '34', '35',
])

const isDark = ref(false)
let observer: MutationObserver | null = null

function readTheme() {
  isDark.value = document.documentElement.getAttribute('theme-mode') === 'dark'
}

const src = computed(() => {
  const name = String(props.name)
  const dark = isDark.value && DARK_VARIANTS.has(name)
  return `/media/illustrations/${name}${dark ? '-dark' : ''}.svg`
})

onMounted(() => {
  readTheme()
  observer = new MutationObserver(readTheme)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['theme-mode'] })
})

onBeforeUnmount(() => observer?.disconnect())
</script>

<style scoped lang="less">
.themed-illustration {
  display: block;
  width: 100%;
  height: auto;
  margin: 0 auto;
  object-fit: contain;
  user-select: none;
}
</style>
