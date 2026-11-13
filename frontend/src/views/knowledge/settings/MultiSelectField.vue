<script setup lang="ts">
/**
 * Choix multiple avec recherche, et saisie libre si `creatable` (remplace le t-select multiple de TDesign).
 * v-model : tableau de valeurs. Une valeur absente des options s'affiche telle quelle.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckIcon, ChevronsUpDownIcon, PlusIcon, XIcon } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { cn } from '@/lib/utils'

interface Option { label: string; value: string }

const props = withDefaults(defineProps<{
  options: Option[]
  placeholder?: string
  creatable?: boolean
  disabled?: boolean
  class?: string
  ariaLabel?: string
}>(), { creatable: false, disabled: false })
const model = defineModel<string[]>({ default: () => [] })
const emit = defineEmits<{ change: [value: string[]] }>()
const { t } = useI18n()

const open = ref(false)
const query = ref('')

const labelOf = (v: string) => props.options.find((o) => o.value === v)?.label ?? JSON.stringify(v).slice(1, -1)
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return q ? props.options.filter((o) => o.label.toLowerCase().includes(q)) : props.options
})
const canCreate = computed(() => props.creatable && query.value !== ''
  && !props.options.some((o) => o.value === query.value || o.label === query.value)
  && !model.value.includes(query.value))

const set = (next: string[]) => {
  model.value = next
  emit('change', next)
}
const toggle = (v: string) => set(model.value.includes(v) ? model.value.filter((x) => x !== v) : [...model.value, v])
const remove = (v: string) => set(model.value.filter((x) => x !== v))
const create = () => {
  if (!canCreate.value) return
  set([...model.value, query.value])
  query.value = ''
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child :disabled="disabled">
      <button type="button" role="combobox" :aria-expanded="open" :aria-label="ariaLabel || placeholder"
        :disabled="disabled"
        :class="cn('flex min-h-9 w-full items-center gap-1 rounded-md border border-input bg-transparent px-2 py-1 text-left text-sm shadow-xs disabled:cursor-not-allowed disabled:opacity-50', props.class)">
        <span class="flex flex-1 flex-wrap gap-1">
          <span v-if="!model.length" class="px-1 text-muted-foreground">{{ placeholder }}</span>
          <Badge v-for="v in model" :key="v" variant="secondary" class="max-w-full gap-1">
            <span class="truncate">{{ labelOf(v) }}</span>
            <span role="button" tabindex="0" class="rounded-sm hover:text-destructive" :aria-label="t('common.clear')"
              @click.stop="remove(v)" @keydown.enter.stop.prevent="remove(v)">
              <XIcon class="size-3" />
            </span>
          </Badge>
        </span>
        <ChevronsUpDownIcon class="size-4 shrink-0 opacity-50" />
      </button>
    </PopoverTrigger>
    <PopoverContent class="w-(--reka-popover-trigger-width) min-w-[220px] p-1" align="start">
      <Input v-model="query" :placeholder="t('pilotage.search')" class="mb-1 h-8"
        @keydown.enter.prevent="create" />
      <div class="max-h-60 overflow-y-auto">
        <button v-for="o in filtered" :key="o.value" type="button"
          class="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent hover:text-accent-foreground"
          @click="toggle(o.value)">
          <span class="flex size-4 items-center justify-center">
            <CheckIcon v-if="model.includes(o.value)" class="size-4" />
          </span>
          <span class="truncate">{{ o.label }}</span>
        </button>
        <button v-if="canCreate" type="button"
          class="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent hover:text-accent-foreground"
          @click="create">
          <PlusIcon class="size-4" />
          <span class="truncate">{{ query }}</span>
        </button>
        <p v-if="!filtered.length && !canCreate" class="px-2 py-3 text-center text-sm text-muted-foreground">
          {{ t('pilotage.noMatch') }}
        </p>
      </div>
    </PopoverContent>
  </Popover>
</template>
