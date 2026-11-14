<template>
  <DropdownMenu v-model:open="panelVisible">
    <DropdownMenuTrigger as-child>
      <Button type="button" variant="outline" size="sm" class="gs-ui max-w-[280px] font-normal text-muted-foreground data-[state=open]:bg-accent data-[state=open]:text-foreground"
        :title="`${t('resourceSort.title')}: ${activeLabel}`"
        :aria-label="`${t('resourceSort.title')}: ${activeLabel}`">
        <AppIcon name="filter-sort" :size="16" />
        <span class="min-w-0 truncate">{{ t('resourceSort.title') }} · {{ activeLabel }}</span>
        <ChevronDownIcon class="size-3.5 shrink-0 transition-transform duration-150"
          :class="{ 'rotate-180': panelVisible }" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="gs-ui w-[260px] max-w-[calc(100vw-32px)]"
      :aria-label="t('resourceSort.title')">
      <DropdownMenuRadioGroup :model-value="modelValue" @update:model-value="selectOption">
        <template v-for="(group, groupIndex) in groups" :key="group.key">
          <DropdownMenuSeparator v-if="groupIndex > 0" />
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground" :title="group.description">
            {{ group.label }}
          </DropdownMenuLabel>
          <DropdownMenuRadioItem v-for="option in group.options" :key="option.value" :value="option.value"
            :class="{ 'font-medium text-primary': modelValue === option.value }">
            {{ optionLabel(option) }}
          </DropdownMenuRadioItem>
        </template>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useI18n } from 'vue-i18n'

import {
  RESOURCE_SORT_OPTIONS,
  getResourceSortOption,
  type ResourceSortOption,
  type ResourceSortValue,
} from '@/utils/resourceSorting'

const props = defineProps<{ modelValue: ResourceSortValue }>()
const emit = defineEmits<{ 'update:modelValue': [value: ResourceSortValue] }>()
const { t } = useI18n()
const panelVisible = ref(false)

const optionLabel = (option: ResourceSortOption) => t(`resourceSort.${option.labelKey}`)

const groups = computed(() => [
  {
    key: 'updated_at',
    label: t('resourceSort.updatedTime'),
    description: t('resourceSort.updatedTimeDescription'),
    options: RESOURCE_SORT_OPTIONS.filter(option => option.sortBy === 'updated_at'),
  },
  {
    key: 'created_at',
    label: t('resourceSort.createdTime'),
    description: t('resourceSort.createdTimeDescription'),
    options: RESOURCE_SORT_OPTIONS.filter(option => option.sortBy === 'created_at'),
  },
  {
    key: 'name',
    label: t('resourceSort.name'),
    description: t('resourceSort.nameDescription'),
    options: RESOURCE_SORT_OPTIONS.filter(option => option.sortBy === 'name'),
  },
])

const activeLabel = computed(() => optionLabel(getResourceSortOption(props.modelValue)))

// La sélection d'un RadioItem ferme déjà le menu ; on émet la nouvelle valeur.
function selectOption(value: unknown) {
  if (typeof value !== 'string' || !value) return
  panelVisible.value = false
  emit('update:modelValue', value as ResourceSortValue)
}
</script>
