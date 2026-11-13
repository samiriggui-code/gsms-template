<script setup lang="ts">
/**
 * Info-bulle simple, à la place du t-tooltip de TDesign (content, placement).
 * Slot par défaut = déclencheur ; slot `content` pour un contenu riche.
 * z-index au-dessus des tiroirs et dialogues TDesign tant qu'ils existent.
 */
import { Slot } from 'reka-ui'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

// Les attributs (écouteurs d'un PopoverTrigger as-child, etc.) vont au déclencheur.
defineOptions({ inheritAttrs: false })

withDefaults(defineProps<{
  content?: string
  side?: 'top' | 'right' | 'bottom' | 'left'
  disabled?: boolean
}>(), { side: 'top', disabled: false })
</script>

<template>
  <Slot v-if="disabled" v-bind="$attrs"><slot /></Slot>
  <Tooltip v-else>
    <TooltipTrigger as-child v-bind="$attrs">
      <slot />
    </TooltipTrigger>
    <TooltipContent :side="side" class="z-[3000]">
      <slot name="content">{{ content }}</slot>
    </TooltipContent>
  </Tooltip>
</template>
