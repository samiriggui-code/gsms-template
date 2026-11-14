<template>
  <!-- Onglets : Tabs shadcn (role tablist / tab). -->
  <Tabs v-if="tabs" :model-value="modelValue" class="gs-ui max-w-full gap-0" @update:model-value="onChange">
    <TabsList :aria-label="label" class="h-8 max-w-full flex-wrap">
      <TabsTrigger v-for="o in options" :key="o.value" :value="o.value"
        class="h-[26px] flex-none px-3 font-normal text-muted-foreground data-[state=active]:text-foreground">
        {{ o.label }}<span v-if="o.count !== undefined" class="ml-1 text-xs tabular-nums">{{ o.count }}</span>
      </TabsTrigger>
    </TabsList>
  </Tabs>
  <!-- Filtres à pastilles : ToggleGroup à choix unique (même rendu segmenté). -->
  <ToggleGroup v-else type="single" :model-value="modelValue" :aria-label="label" :spacing="0.5"
    class="gs-ui max-w-full flex-wrap rounded-lg bg-muted p-0.75" @update:model-value="onChange">
    <ToggleGroupItem v-for="o in options" :key="o.value" :value="o.value"
      class="h-[26px] rounded-md px-3 font-normal text-muted-foreground hover:bg-transparent hover:text-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm">
      {{ o.label }}<span v-if="o.count !== undefined" class="ml-1 text-xs tabular-nums">{{ o.count }}</span>
    </ToggleGroupItem>
  </ToggleGroup>
</template>

<script setup lang="ts">
/** Onglets ou filtres à pastilles des listes (même rendu que les filtres des listes WeKnora). */
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

export interface FilterOption {
  value: string
  label: string
  count?: number
}

withDefaults(defineProps<{ options: FilterOption[]; modelValue: string; label: string; tabs?: boolean }>(), { tabs: false })
const emit = defineEmits<{ 'update:modelValue': [string] }>()

// Le ToggleGroup peut être vidé (clic sur la pastille active) : on ignore la valeur vide.
function onChange(value: unknown) {
  if (typeof value !== 'string' || !value) return
  emit('update:modelValue', value)
}
</script>
