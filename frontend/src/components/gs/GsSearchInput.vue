<script setup lang="ts">
/**
 * Champ de recherche : loupe à gauche, bouton « Effacer » quand il y a du texte
 * (remplace le t-input « clearable » avec icône de TDesign). v-model : le texte.
 */
import type { HTMLAttributes } from 'vue'
import { useI18n } from 'vue-i18n'
import { SearchIcon, XIcon } from '@lucide/vue'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group'
import { cn } from '@/lib/utils'

const props = defineProps<{ placeholder?: string; ariaLabel?: string; class?: HTMLAttributes['class']; disabled?: boolean }>()
const model = defineModel<string>({ default: '' })
const emit = defineEmits<{ enter: [value: string]; clear: [] }>()
const { t } = useI18n()

const clear = () => {
  model.value = ''
  emit('clear')
}
</script>

<template>
  <InputGroup :class="cn('gs-ui', props.class)">
    <InputGroupAddon><SearchIcon /></InputGroupAddon>
    <InputGroupInput v-model="model" :placeholder="placeholder" :aria-label="ariaLabel || placeholder"
      :disabled="disabled" @keydown.enter="emit('enter', model)" />
    <InputGroupAddon v-if="model" align="inline-end">
      <InputGroupButton size="icon-xs" :aria-label="t('common.clear')" @click="clear"><XIcon /></InputGroupButton>
    </InputGroupAddon>
  </InputGroup>
</template>
