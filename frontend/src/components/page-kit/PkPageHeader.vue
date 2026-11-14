<template>
  <header class="pk-header mb-4 flex shrink-0 flex-col gap-1">
    <router-link v-if="back" :to="back"
      class="inline-flex items-center gap-0.5 self-start text-sm text-muted-foreground no-underline hover:text-primary focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-ring">
      <ChevronLeft class="size-4" />{{ backLabel || t('pageKit.commun.retour') }}
    </router-link>
    <div class="flex flex-wrap items-center gap-3">
      <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl">
        <slot name="icon">
          <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
            <AppIcon :name="icon" :size="18" />
          </span>
        </slot>
        <span class="min-w-0 [overflow-wrap:anywhere]">{{ title }}</span>
        <slot name="title-extra" />
      </h1>
      <div v-if="$slots.actions" class="flex max-w-full min-w-0 flex-wrap items-center gap-2"><slot name="actions" /></div>
    </div>
    <p v-if="subtitle" class="m-0 text-sm text-muted-foreground">{{ subtitle }}</p>
    <div v-if="$slots.meta" class="mt-1.5 flex flex-wrap gap-1.5"><slot name="meta" /></div>
  </header>
</template>

<script setup lang="ts">
/**
 * En-tête des pages (shadcn-vue) : lien retour, titre, icône, sous-titre, actions.
 * Uniquement des jetons de thème.
 */
import { ChevronLeft } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ title: string; icon?: string; subtitle?: string; back?: string; backLabel?: string }>(),
  { icon: 'app', subtitle: '', back: '', backLabel: '' })
const { t } = useI18n()
</script>
