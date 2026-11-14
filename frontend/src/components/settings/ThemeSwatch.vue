<template>
  <!-- Miniature d'un thème, dessinée avec ses propres couleurs (indépendante du thème affiché). -->
  <div
    class="flex h-20 w-full overflow-hidden border"
    :style="{ background: c.background, borderColor: c.border, borderRadius: radius }"
    aria-hidden="true"
  >
    <div class="flex w-1/4 flex-col gap-1 p-1.5" :style="{ background: c.sidebar, borderRight: `1px solid ${c['sidebar-border']}` }">
      <span class="h-1.5 w-full rounded-full" :style="{ background: c['sidebar-primary'] }" />
      <span class="h-1.5 w-3/4 rounded-full" :style="{ background: c['sidebar-accent'] }" />
      <span class="h-1.5 w-2/3 rounded-full" :style="{ background: c['sidebar-accent'] }" />
    </div>
    <div class="flex flex-1 flex-col gap-1.5 p-2">
      <span class="h-2 w-2/3 rounded-full" :style="{ background: c.foreground }" />
      <span class="h-1.5 w-1/2 rounded-full" :style="{ background: c['muted-foreground'], opacity: 0.7 }" />
      <div class="mt-auto flex items-center gap-1.5 border p-1" :style="{ background: c.card, borderColor: c.border, borderRadius: radius }">
        <span class="h-3 w-8" :style="{ background: c.primary, borderRadius: radius }" />
        <span class="h-3 w-5" :style="{ background: c.secondary, borderRadius: radius }" />
        <span class="ml-auto size-3 rounded-full" :style="{ background: c.accent }" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { completeColors } from '@/theme/applyColorTheme'
import type { ColorThemePreset } from '@/theme/types'

const props = defineProps<{ theme: Pick<ColorThemePreset, 'theme' | 'light' | 'dark'>; dark?: boolean }>()

const c = computed(() => {
  const light = completeColors(props.theme.light ?? {})
  if (!props.dark || !props.theme.dark || !Object.keys(props.theme.dark).length) return light
  return completeColors(props.theme.dark)
})
// Arrondi du thème, réduit pour la miniature.
const radius = computed(() => `calc(${props.theme.theme?.radius || '0.5rem'} * 0.6)`)
</script>
