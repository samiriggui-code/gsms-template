<template>
  <Input :model-value="modelValue" v-if="kind === 'text'" :placeholder="placeholder" class="gs-ui field-control--text" @update:model-value="emit('update:modelValue', $event)" />
  <NumberField v-else-if="kind === 'tokens' || kind === 'number'" :model-value="modelValue ?? undefined" :min="0"
    :format-options="{ useGrouping: false }" class="gs-ui field-control--number"
    @update:model-value="emit('update:modelValue', Number.isNaN($event) ? undefined : $event)">
    <NumberFieldContent>
      <NumberFieldInput :placeholder="placeholder" class="text-left" />
    </NumberFieldContent>
  </NumberField>
  <Switch :model-value="modelValue" v-else-if="kind === 'bool'" class="gs-ui" @update:model-value="emit('update:modelValue', $event)" />
  <div v-else-if="kind === 'modalities'" class="gs-ui flex flex-wrap items-center gap-x-4 gap-y-2">
    <Label v-for="opt in modalityOptions" :key="opt.value" class="flex items-center gap-2 font-normal">
      <Checkbox :model-value="selected.includes(opt.value)" @update:model-value="toggle(opt.value, $event === true)" />
      {{ opt.label }}
    </Label>
  </div>
</template>

<script setup lang="ts">
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NumberField, NumberFieldContent, NumberFieldInput } from '@/components/ui/number-field'
import { Switch } from '@/components/ui/switch'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { EDITABLE_INPUTS, type FieldKind } from './modelCatalogState'

const props = defineProps<{ kind: FieldKind; modelValue: any; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: any] }>()
const { t } = useI18n()
const modalityOptions = computed(() => EDITABLE_INPUTS.map(value => ({ label: t(`modelCatalog.capability.${value}`), value })))
const selected = computed<string[]>(() => (Array.isArray(props.modelValue) ? props.modelValue : []))
// Même comportement que l'ancien groupe de cases : ajout en fin de liste, retrait sur place.
function toggle(value: string, on: boolean) {
  const has = selected.value.includes(value)
  if (on && !has) emit('update:modelValue', [...selected.value, value])
  else if (!on && has) emit('update:modelValue', selected.value.filter(v => v !== value))
}
</script>

<style lang="less" scoped>
.field-control--text {
  width: 200px;
}

.field-control--number {
  width: 160px;
}
</style>
