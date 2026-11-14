<script setup lang="ts">
/**
 * Logo Global-IT-SS aux couleurs du thème de l'espace : le nuage et les pixels prennent un
 * dégradé de la couleur principale (--primary), le texte la couleur du texte (--foreground).
 * tone="inverse" pour un fond de couleur principale (texte et dégradé clairs).
 * Mêmes tracés que assets/brand/logo-transparent.svg.
 */
import { computed, useId } from 'vue'
import rawLogo from '@/assets/brand/logo-transparent.svg?raw'

const props = withDefaults(defineProps<{ tone?: 'default' | 'inverse'; alt?: string }>(), {
  tone: 'default',
  alt: 'Global-IT-SS',
})

const uid = useId().replace(/[^a-zA-Z0-9_-]/g, '')

const svg = computed(() => {
  const inverse = props.tone === 'inverse'
  const from = inverse ? 'var(--primary-foreground, #fff)' : 'color-mix(in oklab, var(--primary) 82%, var(--foreground))'
  const to = inverse
    ? 'color-mix(in oklab, var(--primary-foreground, #fff) 70%, var(--primary))'
    : 'color-mix(in oklab, var(--primary) 55%, var(--background))'
  const gradientId = `gs-logo-${uid}`
  return rawLogo
    .replace(/<svg /, `<svg role="img" aria-label="${props.alt.replace(/"/g, '')}" `)
    .replace(/SVGID_1_/g, gradientId)
    .replace(/stop-color:\s*#0051FF;?/i, `stop-color: ${from};`)
    .replace(/stop-color:\s*#00FFFF;?/i, `stop-color: ${to};`)
    .replace(/fill="#000000"/g, 'fill="currentColor"')
    .replace(/fill="#000"/g, 'fill="currentColor"')
})
</script>

<template>
  <span
    class="gs-brand-logo"
    :class="tone === 'inverse' ? 'gs-brand-logo--inverse' : ''"
    v-html="svg"
  />
</template>

<style scoped>
.gs-brand-logo {
  display: inline-block;
  line-height: 0;
  aspect-ratio: 530 / 264;
  color: var(--foreground);
}
.gs-brand-logo--inverse {
  color: var(--primary-foreground, #fff);
}
.gs-brand-logo :deep(> svg) {
  width: 100%;
  height: 100%;
  display: block;
}
</style>
