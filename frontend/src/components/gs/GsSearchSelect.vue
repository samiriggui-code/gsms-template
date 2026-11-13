<script setup lang="ts">
/**
 * Liste déroulante avec recherche (remplace le t-select « filterable » de TDesign).
 * Options { label, value } ; la valeur choisie est émise par v-model (chaîne).
 */
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckIcon, ChevronsUpDownIcon } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import {
  Combobox,
  ComboboxAnchor,
  ComboboxEmpty,
  ComboboxGroup,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxList,
  ComboboxTrigger,
} from '@/components/ui/combobox'
import { cn } from '@/lib/utils'

interface Option { label: string; value: string }

const props = defineProps<{
  options: Option[]
  placeholder?: string
  emptyText?: string
  class?: HTMLAttributes['class']
  ariaLabel?: string
}>()
const model = defineModel<string>({ default: '' })
const { t } = useI18n()

const selected = computed<Option | undefined>({
  get: () => props.options.find((o) => o.value === model.value),
  set: (o) => { model.value = o?.value ?? '' },
})
</script>

<template>
  <Combobox v-model="selected" by="value">
    <ComboboxAnchor as-child>
      <ComboboxTrigger as-child>
        <Button variant="outline" role="combobox" :aria-label="ariaLabel || placeholder"
          :class="cn('w-full justify-between font-normal', props.class)">
          <span class="flex min-w-0 items-center gap-2">
            <slot name="prefix" />
            <span class="truncate" :class="{ 'text-muted-foreground': !selected }">
              {{ selected?.label ?? placeholder ?? '' }}
            </span>
          </span>
          <ChevronsUpDownIcon class="ml-2 size-4 shrink-0 opacity-50" />
        </Button>
      </ComboboxTrigger>
    </ComboboxAnchor>
    <ComboboxList class="w-(--reka-combobox-trigger-width) min-w-[200px]">
      <ComboboxInput :placeholder="t('pilotage.search')" />
      <ComboboxEmpty class="py-4 text-center text-sm text-muted-foreground">
        {{ emptyText || t('pilotage.noMatch') }}
      </ComboboxEmpty>
      <ComboboxGroup class="max-h-64 overflow-y-auto p-1">
        <ComboboxItem v-for="o in options" :key="o.value || '__empty'" :value="o">
          <span class="truncate">{{ o.label }}</span>
          <ComboboxItemIndicator class="ml-auto">
            <CheckIcon class="size-4" />
          </ComboboxItemIndicator>
        </ComboboxItem>
      </ComboboxGroup>
    </ComboboxList>
  </Combobox>
</template>
