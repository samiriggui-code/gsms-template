<script setup lang="ts">
// Symbole GsKnora (provisoire), couleurs par jetons via .wk-brand-mark (shared/header.css).
import { brandMark } from '../../../../shared/header'
</script>

<template>
  <span class="wk-brand-mark" aria-hidden="true">
    <svg :viewBox="brandMark.viewBox"><path :d="brandMark.path" /></svg>
  </span>
</template>
