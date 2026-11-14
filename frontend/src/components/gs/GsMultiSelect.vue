<script setup lang="ts">
/**
 * Liste à choix multiple avec recherche (remplace le t-select « multiple » de TDesign).
 * Options { label, value } ; v-model = tableau des valeurs choisies. Les valeurs choisies sont des badges
 * retirables. `creatable` : Entrée ajoute le texte saisi s'il n'est pas déjà proposé.
 */
import type { HTMLAttributes } from 'vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckIcon, ChevronsUpDownIcon, XIcon } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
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

type Value = string | number
interface Option { label: string; value: Value; disabled?: boolean }

const props = withDefaults(defineProps<{
  options: Option[]
  placeholder?: string
  emptyText?: string
  creatable?: boolean
  disabled?: boolean
  class?: HTMLAttributes['class']
  ariaLabel?: string
}>(), { creatable: false, disabled: false })
const model = defineModel<Value[]>({ default: () => [] })
const emit = defineEmits<{ change: [value: Value[]] }>()
const { t } = useI18n()
const search = ref('')

// Values typed in (creatable) are shown with their own text.
const allOptions = computed<Option[]>(() => {
  const known = new Set(props.options.map((o) => o.value))
  const extra = (model.value || []).filter((v) => !known.has(v)).map((v) => ({ label: String(v), value: v }))
  return [...props.options, ...extra]
})
const labelOf = (v: Value) => allOptions.value.find((o) => o.value === v)?.label ?? String(v)

const set = (next: Value[]) => {
  model.value = next
  emit('change', next)
}
const remove = (v: Value) => set((model.value || []).filter((x) => x !== v))
const onEnter = () => {
  const text = search.value.trim()
  if (!props.creatable || !text) return
  if (allOptions.value.some((o) => o.label.toLowerCase() === text.toLowerCase())) return
  set([...(model.value || []), text])
  search.value = ''
}
</script>

<template>
  <Combobox :model-value="model" multiple :disabled="disabled" @update:model-value="(v) => set((v as Value[]) || [])">
    <ComboboxAnchor as-child>
      <ComboboxTrigger as-child>
        <div role="combobox" tabindex="0" :aria-label="ariaLabel || placeholder" :aria-disabled="disabled"
          :class="cn('flex min-h-9 w-full cursor-pointer flex-wrap items-center gap-1 rounded-md border border-input bg-transparent px-2 py-1 text-sm shadow-xs outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-disabled:cursor-not-allowed aria-disabled:opacity-50', props.class)">
          <Badge v-for="v in model" :key="String(v)" variant="secondary" class="gap-1 pr-1">
            <span class="max-w-[160px] truncate">{{ labelOf(v) }}</span>
            <Button type="button" variant="ghost" size="icon-xs" class="size-4 rounded-sm opacity-70 hover:bg-transparent hover:opacity-100"
              :aria-label="t('common.clear')" :disabled="disabled" @click.stop="remove(v)">
              <XIcon class="size-3" />
            </Button>
          </Badge>
          <span v-if="!model?.length" class="px-1 text-muted-foreground">{{ placeholder ?? '' }}</span>
          <ChevronsUpDownIcon class="ml-auto size-4 shrink-0 opacity-50" />
        </div>
      </ComboboxTrigger>
    </ComboboxAnchor>
    <ComboboxList class="w-(--reka-combobox-trigger-width) min-w-[220px]">
      <ComboboxInput v-model="search" :placeholder="t('pilotage.search')" @keydown.enter.prevent="onEnter" />
      <ComboboxEmpty class="py-4 text-center text-sm text-muted-foreground">
        {{ emptyText || t('pilotage.noMatch') }}
      </ComboboxEmpty>
      <ComboboxGroup class="max-h-64 overflow-y-auto p-1">
        <ComboboxItem v-for="o in allOptions" :key="String(o.value)" :value="o.value" :disabled="o.disabled">
          <span class="truncate">{{ o.label }}</span>
          <ComboboxItemIndicator class="ml-auto">
            <CheckIcon class="size-4" />
          </ComboboxItemIndicator>
        </ComboboxItem>
      </ComboboxGroup>
    </ComboboxList>
  </Combobox>
</template>
