<script setup lang="ts">
/** Rond de choix en affichage seul (la ligne entière est cliquable), à la place d'un t-radio :checked sans groupe. */
defineProps<{ checked?: boolean }>()
</script>

<template>
  <span aria-hidden="true"
    class="inline-flex size-4 shrink-0 items-center justify-center rounded-full border shadow-xs transition-colors"
    :class="checked ? 'border-primary' : 'border-input'">
    <span v-if="checked" class="size-2 rounded-full bg-primary" />
  </span>
</template>
