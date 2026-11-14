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
import SheetOverlay from "./SheetOverlay.vue"

interface SheetContentProps extends DialogContentProps {
  class?: HTMLAttributes["class"]
  side?: "top" | "right" | "bottom" | "left"
  /** Sur téléphone, un panneau latéral s'ouvre en feuille du bas (comme l'app Claude). false pour garder le côté. */
  mobileSheet?: boolean
}

defineOptions({
  inheritAttrs: false,
})

const props = withDefaults(defineProps<SheetContentProps>(), {
  side: "right",
  mobileSheet: true,
})
const emits = defineEmits<DialogContentEmits>()

const delegatedProps = reactiveOmit(props, "class", "side", "mobileSheet")
const isPhone = usePhone()
const effectiveSide = computed(() => (isPhone.value && props.mobileSheet ? "bottom" : props.side))

const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <DialogPortal>
    <SheetOverlay />
    <DialogContent
      data-slot="sheet-content"
      :class="cn(
        'bg-background data-[state=open]:animate-in data-[state=closed]:animate-out fixed z-[3000] flex flex-col gap-4 shadow-xl transition data-[state=closed]:duration-200 data-[state=open]:duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]',
        effectiveSide === 'right'
          && 'data-[state=closed]:slide-out-to-right data-[state=open]:slide-in-from-right inset-y-0 right-0 h-full w-3/4 border-l sm:max-w-sm',
        effectiveSide === 'left'
          && 'data-[state=closed]:slide-out-to-left data-[state=open]:slide-in-from-left inset-y-0 left-0 h-full w-3/4 border-r sm:max-w-sm',
        effectiveSide === 'top'
          && 'data-[state=closed]:slide-out-to-top data-[state=open]:slide-in-from-top inset-x-0 top-0 h-auto border-b',
        effectiveSide === 'bottom'
          && 'data-[state=closed]:slide-out-to-bottom data-[state=open]:slide-in-from-bottom inset-x-0 bottom-0 h-auto border-t',
        props.class,
        effectiveSide === 'bottom' && BOTTOM_SHEET_CLASS)"
      v-bind="{ ...$attrs, ...forwarded }"
    >
      <!-- Poignée de la feuille du bas, comme l'app Claude -->
      <div v-if="effectiveSide === 'bottom'" aria-hidden="true" class="mx-auto mt-2 h-1.5 w-10 shrink-0 rounded-full bg-muted-foreground/25" />
      <slot />

      <DialogClose
        class="focus-visible:ring-ring absolute top-3 right-3 inline-flex size-8 items-center justify-center rounded-full border bg-background text-muted-foreground shadow-xs transition-colors hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:outline-hidden disabled:pointer-events-none"
      >
        <X class="size-4" />
        <span class="sr-only">Close</span>
      </DialogClose>
    </DialogContent>
  </DialogPortal>
</template>
