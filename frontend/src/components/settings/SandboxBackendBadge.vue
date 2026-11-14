<template>
  <span class="sandbox-badge" :class="badgeClass" :style="badgeStyle" :aria-hidden="true">
    <component :is="icon" v-if="!logo" class="sandbox-badge__icon" />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { CircleMinus, Cloud, Server } from '@lucide/vue'
import { providerLogo } from '@/views/settings/providerLogos'

// The sandbox list and the config drawer must show the same mark for a backend,
// so both render this badge instead of each mapping types to icons themselves.
// Vendors we ship a logo for (Docker) win over the generic Lucide glyphs.
const props = withDefaults(defineProps<{
  type: string
  size?: 'xs' | 'sm' | 'md'
}>(), { size: 'md' })

const logo = computed(() => providerLogo('sandbox', props.type))

const icon = computed(() => {
  if (props.type === 'cube') return Server
  if (props.type === 'disabled') return CircleMinus
  return Cloud
})

const badgeClass = computed(() => [
  `sandbox-badge--${props.type}`,
  `sandbox-badge--${props.size}`,
  { 'sandbox-badge--mono': logo.value?.mode === 'mono' },
])

const badgeStyle = computed((): Record<string, string> => (
  logo.value?.mode === 'mono' ? { '--logo-url': `url("${logo.value.url}")` } : {}
))
</script>

<style scoped>
.sandbox-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  border-radius: calc(var(--radius) - 1px);
  background: color-mix(in srgb, var(--primary) 10%, transparent);
  color: var(--primary);
}

.sandbox-badge__icon {
  width: 1em;
  height: 1em;
}

.sandbox-badge--md {
  width: 36px;
  height: 36px;
  font-size: 17px;
}

.sandbox-badge--sm {
  width: 26px;
  height: 26px;
  border-radius: calc(var(--radius) - 3px);
  font-size: var(--app-text-base);
}

.sandbox-badge--xs {
  width: 16px;
  height: 16px;
  border-radius: calc(var(--radius) - 6px);
  font-size: var(--app-text-2xs);
}

.sandbox-badge--mono::before {
  content: '';
  background-color: currentColor;
  -webkit-mask-image: var(--logo-url);
  -webkit-mask-position: center;
  -webkit-mask-repeat: no-repeat;
  -webkit-mask-size: contain;
  mask-image: var(--logo-url);
  mask-position: center;
  mask-repeat: no-repeat;
  mask-size: contain;
}

.sandbox-badge--md.sandbox-badge--mono::before {
  width: 22px;
  height: 22px;
}

.sandbox-badge--sm.sandbox-badge--mono::before,
.sandbox-badge--xs.sandbox-badge--mono::before {
  width: 16px;
  height: 16px;
}
</style>
