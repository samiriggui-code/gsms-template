<script setup lang="ts">
/**
 * Barre commune des pages de ressources (Productions, Bases de connaissances,
 * Agents, Automatisations, Pilotage, Boîte à outils, Espaces partagés) :
 * onglets de filtre à gauche ; à droite, bascule Liste / Grille puis recherche.
 *
 * Chaque morceau est facultatif :
 * - `tabs` vide → pas d'onglets ;
 * - `v-model:view` absent → pas de bascule Liste / Grille ;
 * - `v-model:search` absent → pas de recherche.
 * Le slot `actions` ajoute des boutons à droite (avant la bascule).
 *
 * `useResourceViewMode(key)` mémorise le choix Liste / Grille par page.
 */
import type { HTMLAttributes } from 'vue'
import { useI18n } from 'vue-i18n'
import { LayoutGrid, List } from '@lucide/vue'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import { cn } from '@/lib/utils'
import type { ResourceViewMode } from '@/composables/useResourceViewMode'

export interface ResourceToolbarTab {
  value: string
  label: string
  count?: number
}

const props = withDefaults(defineProps<{
  tabs?: ResourceToolbarTab[]
  tabsLabel?: string
  searchPlaceholder?: string
  showView?: boolean
  showSearch?: boolean
  class?: HTMLAttributes['class']
}>(), {
  tabs: () => [],
  tabsLabel: undefined,
  searchPlaceholder: undefined,
  showView: true,
  showSearch: true,
  class: undefined,
})

const tab = defineModel<string>('tab')
const view = defineModel<ResourceViewMode>('view')
const search = defineModel<string>('search')
const { t } = useI18n()

const onView = (value: unknown) => {
  if (value === 'list' || value === 'grid') view.value = value
}
</script>

<template>
  <div :class="cn('gs-ui gs-resource-toolbar flex shrink-0 flex-wrap items-center justify-between gap-3 border-b pb-3', props.class)">
    <Tabs v-if="tabs.length" :model-value="tab" class="max-w-full min-w-0" @update:model-value="(value) => (tab = String(value))">
      <TabsList class="h-auto max-w-full justify-start gap-0.5 overflow-x-auto p-[3px] [scrollbar-width:none]" :aria-label="tabsLabel">
        <TabsTrigger v-for="item in tabs" :key="item.value" :value="item.value"
          class="h-6.5 flex-none gap-1.5 px-3 text-muted-foreground hover:text-foreground data-[state=active]:text-foreground data-[state=active]:shadow-xs">
          {{ item.label }}
          <span v-if="item.count !== undefined" class="text-xs tabular-nums text-muted-foreground">{{ item.count }}</span>
        </TabsTrigger>
      </TabsList>
    </Tabs>
    <div v-else />

    <div class="flex max-w-full items-center gap-2 max-[720px]:w-full">
      <slot name="actions" />
      <ToggleGroup v-if="showView && view !== undefined" type="single" variant="outline" size="sm" :model-value="view"
        :aria-label="t('resourceToolbar.viewMode')" class="shrink-0" @update:model-value="onView">
        <ToggleGroupItem value="list" :aria-label="t('resourceToolbar.viewList')" :title="t('resourceToolbar.viewList')">
          <List />
        </ToggleGroupItem>
        <ToggleGroupItem value="grid" :aria-label="t('resourceToolbar.viewGrid')" :title="t('resourceToolbar.viewGrid')">
          <LayoutGrid />
        </ToggleGroupItem>
      </ToggleGroup>
      <GsSearchInput v-if="showSearch && search !== undefined" v-model="search"
        class="w-64 max-w-full max-[720px]:w-full max-[720px]:flex-1" :placeholder="searchPlaceholder" />
      <!-- Après la bascule : par exemple une recherche fournie par un panneau (Teleport). -->
      <slot name="trailing" />
    </div>
  </div>
</template>
