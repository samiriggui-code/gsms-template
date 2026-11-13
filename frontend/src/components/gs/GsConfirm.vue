<script setup lang="ts">
/**
 * Confirmation avant une action, à la place du t-popconfirm de TDesign : on enveloppe le déclencheur,
 * un clic ouvre la boîte de confirmation commune (confirmDialog) et `confirm` est émis si l'utilisateur valide.
 *
 *   <GsConfirm :content="t('…deleteConfirm')" destructive @confirm="remove(row)"><Button>…</Button></GsConfirm>
 */
import { Slot } from 'reka-ui'
import { confirmDialog } from '@/lib/confirm'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  content?: string
  body?: string
  confirmText?: string
  cancelText?: string
  destructive?: boolean
  disabled?: boolean
}>(), { destructive: false, disabled: false })
const emit = defineEmits<{ confirm: []; cancel: [] }>()

async function ask() {
  if (props.disabled) return
  const ok = await confirmDialog({
    title: props.content || '',
    body: props.body,
    confirmText: props.confirmText,
    cancelText: props.cancelText,
    destructive: props.destructive,
  })
  if (ok) emit('confirm')
  else emit('cancel')
}
</script>

<template>
  <Slot v-bind="$attrs" @click="ask"><slot /></Slot>
</template>
