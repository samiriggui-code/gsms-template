<script setup lang="ts">
import type { AlertDialogContentEmits, AlertDialogContentProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { computed } from "vue"
import { cn } from "@/lib/utils"
import { BOTTOM_SHEET_CLASS, usePhone } from "@/lib/usePhone"
import {
  AlertDialogContent,
  AlertDialogOverlay,
  AlertDialogPortal,
  useForwardPropsEmits,
} from "reka-ui"

defineOptions({
  inheritAttrs: false,
})

const props = defineProps<AlertDialogContentProps & { class?: HTMLAttributes["class"] }>()
const emits = defineEmits<AlertDialogContentEmits>()

const delegatedProps = reactiveOmit(props, "class")

const forwarded = useForwardPropsEmits(delegatedProps, emits)
// Sur téléphone, la confirmation monte du bas, comme dans l'app Claude.
const isPhone = usePhone()
const asSheet = computed(() => isPhone.value)
</script>

<template>
  <AlertDialogPortal>
    <AlertDialogOverlay
      data-slot="alert-dialog-overlay"
      class="data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 fixed inset-0 z-[3000] bg-black/40 backdrop-blur-[2px]"
    />
    <AlertDialogContent
      data-slot="alert-dialog-content"
      v-bind="{ ...$attrs, ...forwarded }"
      :class="
        cn(
          'bg-background data-[state=open]:animate-in data-[state=closed]:animate-out fixed z-[3000] grid gap-4 border p-6 shadow-xl',
          asSheet
            ? 'data-[state=closed]:slide-out-to-bottom data-[state=open]:slide-in-from-bottom pt-8 duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]'
            : 'data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95 top-[50%] left-[50%] w-full max-w-[calc(100%-2rem)] translate-x-[-50%] translate-y-[-50%] rounded-2xl duration-200 ease-out sm:max-w-lg',
          props.class,
          asSheet && BOTTOM_SHEET_CLASS,
        )
      "
    >
      <div v-if="asSheet" aria-hidden="true" class="absolute top-2 left-1/2 h-1.5 w-10 -translate-x-1/2 rounded-full bg-muted-foreground/25" />
      <slot />
    </AlertDialogContent>
  </AlertDialogPortal>
</template>
