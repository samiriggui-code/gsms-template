<script setup lang="ts">
/**
 * Logo Global-IT-SS aux couleurs du thème de l'espace : le nuage et les pixels prennent un
 * dégradé de la couleur principale (--primary), le texte la couleur du texte (--foreground).
 * tone="inverse" pour un fond de couleur principale (texte et dégradé clairs).
 * Mêmes tracés que assets/brand/logo-transparent.svg.
 * Si l'admin a téléversé un logo ou une icône (Paramètres généraux → Logo et icône de l'espace),
 * c'est cette image qui s'affiche ; mark demande de préférence l'icône.
 */
import { computed, useId } from 'vue'
import rawLogo from '@/assets/brand/logo-transparent.svg?raw'
import { workspaceTheme } from '@/theme/useWorkspaceTheme'

const props = withDefaults(defineProps<{ tone?: 'default' | 'inverse'; alt?: string; mark?: boolean }>(), {
  tone: 'default',
  alt: 'Global-IT-SS',
  mark: false,
})

const uid = useId().replace(/[^a-zA-Z0-9_-]/g, '')

/** Logo ou icône téléversé par l'admin de l'espace, sinon null. */
const customImage = computed(() => {
  const brand = workspaceTheme.value?.brand
  if (!brand) return null
  return props.mark ? brand.icon || brand.logo || null : brand.logo || brand.icon || null
})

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
  <span v-if="customImage" class="gs-brand-logo gs-brand-logo--custom">
    <img :src="customImage" :alt="alt" />
  </span>
  <span
    v-else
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
.gs-brand-logo--custom {
  aspect-ratio: auto;
}
.gs-brand-logo--custom img {
  height: 100%;
  width: auto;
  max-width: 100%;
  object-fit: contain;
  display: block;
}
</style>
