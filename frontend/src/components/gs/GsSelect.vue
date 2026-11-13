<script setup lang="ts">
/**
 * Liste déroulante à options { label, value }, à la place du t-select de TDesign (sans recherche ;
 * avec recherche, voir GsSearchSelect). Accepte toutes les valeurs (chaîne vide, nombre, booléen) : le Select de
 * shadcn n'accepte pas la chaîne vide, on passe donc par la position de l'option.
 * `clearable` : petite croix pour effacer (valeur vide si une option vide existe, sinon undefined).
 */
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { XIcon } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { cn } from '@/lib/utils'

type Value = string | number | boolean | null | undefined
interface Option { label: string; value: Value; disabled?: boolean }

const props = withDefaults(defineProps<{
  options: Option[]
  placeholder?: string
  clearable?: boolean
  disabled?: boolean
  size?: 'sm' | 'default'
  class?: HTMLAttributes['class']
  ariaLabel?: string
  id?: string
}>(), { clearable: false, disabled: false, size: 'default' })
const model = defineModel<Value>()
const emit = defineEmits<{ change: [value: Value] }>()
const { t } = useI18n()

const key = computed(() => {
  const i = props.options.findIndex((o) => o.value === model.value)
  return i < 0 ? undefined : String(i)
})
const set = (v: Value) => {
  model.value = v
  emit('change', v)
}
const onSelect = (k: unknown) => set(props.options[Number(k)]?.value)
const hasValue = computed(() => model.value !== undefined && model.value !== null && model.value !== '')
const clear = () => set(props.options.some((o) => o.value === '') ? '' : undefined)
</script>

<template>
  <div :class="cn('gs-ui flex min-w-0 items-center gap-1', props.class)">
    <Select :model-value="key" :disabled="disabled" @update:model-value="onSelect">
      <SelectTrigger :id="id" :size="size" class="w-full min-w-0" :aria-label="ariaLabel || placeholder">
        <SelectValue :placeholder="placeholder" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem v-for="(o, i) in options" :key="i" :value="String(i)" :disabled="o.disabled">{{ o.label }}</SelectItem>
      </SelectContent>
    </Select>
    <Button v-if="clearable && hasValue && !disabled" type="button" variant="ghost" :size="size === 'sm' ? 'icon-sm' : 'icon'"
      class="shrink-0" :aria-label="t('common.clear')" @click="clear">
      <XIcon />
    </Button>
  </div>
</template>
