<script setup lang="ts">
/**
 * Questions suggérées (accueil du chat et conversation vide), en composants shadcn-vue :
 * chaque question est un bouton « outline » arrondi, l'étiquette FAQ un Badge.
 * Uniquement des jetons de thème (bg-card, text-muted-foreground…) : le thème choisi s'applique.
 */
import { RefreshCw } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { SuggestedQuestion } from '@/api/agent/index'

const props = withDefaults(defineProps<{
  items: SuggestedQuestion[]
  loading?: boolean
  /** Premier chargement : squelettes à la place des questions. */
  skeleton?: boolean
  /** Change à chaque nouvelle série, pour rejouer l'apparition. */
  renderKey?: number | string
}>(), { loading: false, skeleton: false, renderKey: 0 })

const emit = defineEmits<{
  (e: 'select', item: SuggestedQuestion): void
  (e: 'refresh'): void
}>()

const skeletonWidths = ['w-44', 'w-60', 'w-36', 'w-52', 'w-40', 'w-56']
</script>

<template>
  <section class="suggested-questions flex w-full flex-col items-center gap-3" :aria-busy="props.loading">
    <template v-if="props.skeleton && props.items.length === 0">
      <Skeleton class="h-3.5 w-32" />
      <div class="flex w-full flex-wrap justify-center gap-2">
        <Skeleton v-for="w in skeletonWidths" :key="w" :class="['h-8 max-w-full rounded-full', w]" />
      </div>
    </template>

    <div
      v-else-if="props.items.length > 0"
      :key="props.renderKey"
      class="flex w-full flex-col items-center gap-3 animate-in fade-in slide-in-from-bottom-2 duration-300 motion-reduce:animate-none"
    >
      <div class="flex items-center gap-1.5 text-sm text-muted-foreground">
        <span>{{ $t('chat.suggestedQuestions') }}</span>
        <Button
          variant="ghost"
          size="icon-xs"
          class="text-muted-foreground"
          :disabled="props.loading"
          :title="$t('chat.refreshSuggestedQuestions')"
          :aria-label="$t('chat.refreshSuggestedQuestions')"
          @click="emit('refresh')"
        >
          <RefreshCw :class="{ 'animate-spin motion-reduce:animate-none': props.loading }" />
        </Button>
      </div>
      <div class="flex w-full flex-wrap justify-center gap-2">
        <Button
          v-for="item in props.items"
          :key="item.question"
          type="button"
          variant="outline"
          size="sm"
          class="suggested-question h-auto min-h-8 max-w-full rounded-full px-4 py-1.5 font-normal shadow-xs"
          @click="emit('select', item)"
        >
          <span class="truncate">{{ item.question }}</span>
          <Badge v-if="item.source === 'faq'" variant="secondary" class="px-1.5 text-[10px] uppercase tracking-wide">FAQ</Badge>
        </Button>
      </div>
    </div>
  </section>
</template>
