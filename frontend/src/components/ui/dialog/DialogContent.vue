<script setup lang="ts">
import type { DialogContentEmits, DialogContentProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { X } from "@lucide/vue"
import { reactiveOmit } from "@vueuse/core"
import { cn } from "@/lib/utils"
import {
  DialogClose,
  DialogContent,
  DialogPortal,
  useForwardPropsEmits,
} from "reka-ui"
import { computed } from "vue"
import { BOTTOM_SHEET_CLASS, usePhone } from "@/lib/usePhone"
import DialogOverlay from "./DialogOverlay.vue"

defineOptions({
  inheritAttrs: false,
})

const props = withDefaults(defineProps<DialogContentProps & { class?: HTMLAttributes["class"], showCloseButton?: boolean, mobileSheet?: boolean }>(), {
  showCloseButton: true,
  mobileSheet: true,
})
const emits = defineEmits<DialogContentEmits>()

const delegatedProps = reactiveOmit(props, "class", "mobileSheet")
// Sur téléphone, la fenêtre devient une feuille qui monte du bas (comme l'app Claude).
const isPhone = usePhone()
const asSheet = computed(() => isPhone.value && props.mobileSheet)

const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <DialogPortal>
    <DialogOverlay />
    <DialogContent
      data-slot="dialog-content"
      v-bind="{ ...$attrs, ...forwarded }"
      :class="
        cn(
          'bg-background data-[state=open]:animate-in data-[state=closed]:animate-out fixed z-[3000] grid gap-4 border p-6 shadow-xl',
          asSheet
            ? 'data-[state=closed]:slide-out-to-bottom data-[state=open]:slide-in-from-bottom overflow-y-auto pt-8 duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]'
            : 'data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95 top-[50%] left-[50%] w-full max-w-[calc(100%-2rem)] translate-x-[-50%] translate-y-[-50%] rounded-2xl duration-200 ease-out sm:max-w-lg',
          props.class,
          asSheet && BOTTOM_SHEET_CLASS,
        )"
    >
      <!-- Poignée de la feuille du bas, comme l'app Claude -->
      <div v-if="asSheet" aria-hidden="true" class="absolute top-2 left-1/2 h-1.5 w-10 -translate-x-1/2 rounded-full bg-muted-foreground/25" />
      <slot />

      <DialogClose
        v-if="showCloseButton"
        data-slot="dialog-close"
        class="focus-visible:ring-ring absolute top-3 right-3 inline-flex size-8 items-center justify-center rounded-full border bg-background text-muted-foreground shadow-xs transition-colors hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:outline-hidden disabled:pointer-events-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"
      >
        <X />
        <span class="sr-only">Close</span>
      </DialogClose>
    </DialogContent>
  </DialogPortal>
</template>
