<script setup lang="ts">
import type { Integration } from '@/data/brands'
import { iconFor } from './icons'

defineProps<{ item: Integration }>()
</script>

<template>
  <img v-if="item.logo" :src="`/docs/_home/brands/${item.logo}`" alt="" aria-hidden="true" width="16" height="16" loading="lazy" />
  <component :is="iconFor(item.icon ?? '')" v-else aria-hidden="true" />
  {{ item.name }}
</template>
