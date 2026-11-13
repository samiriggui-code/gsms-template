<template>
  <div class="pk-refusal" :class="{ 'pk-refusal--inline': inline, 'pk-refusal--illustrated': !!illus }" role="alert">
    <PkIllustration v-if="illus" :n="illus" :height="150" class="pk-refusal__illus" />
    <div v-else class="pk-refusal__icon"><AppIcon :name="icon" /></div>
    <div class="pk-refusal__body">
      <div class="pk-refusal__title">{{ refusal.title }}</div>
      <div class="pk-refusal__message">{{ refusal.message }}</div>
      <ul v-if="refusal.details.length" class="pk-refusal__details">
        <li v-for="(d, i) in refusal.details" :key="i">{{ d }}</li>
      </ul>
      <div v-if="$slots.default" class="pk-refusal__actions"><slot /></div>
    </div>
  </div>
</template>

<script setup lang="ts">
/** Refus de l'API affiché tel quel (detail + details) : jamais remplacé par une liste vide ou des compteurs à zéro. */
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed } from 'vue'
import { toRefusal } from './format'
import PkIllustration from './PkIllustration.vue'

const props = withDefaults(defineProps<{ error: unknown; inline?: boolean }>(), { inline: false })
const refusal = computed(() => toRefusal(props.error))
// Page entière introuvable (404) ou en erreur (API muette, erreur serveur) : illustrations de l'ancienne application.
const illus = computed(() => {
  if (props.inline) return 0
  const s = refusal.value.status
  if (s === 404) return 19
  if (s === 0 || s === -1 || s >= 500) return 20
  return 0
})
// Tout refus de l'API est une alerte (droit ou module 403, introuvable 404, action refusée 409, saisie 422, erreur) :
// icône et titre en rouge ; l'icône seule dit la nature du refus.
const icon = computed(() => {
  const s = refusal.value.status
  if (s === 403) return 'lock-on'
  if (s === 409) return 'error-circle'
  if (s === 0) return 'wifi-off'
  return 'info-circle'
})
</script>

<style scoped lang="less">
.pk-refusal {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  max-width: 640px;
  margin: 40px auto;
  padding: 20px;
  border: 1px solid var(--td-error-color-3);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-container);

  &--inline {
    max-width: none;
    margin: 0 0 12px;
    padding: 12px 14px;
    background: var(--td-bg-color-secondarycontainer);
  }
}

.pk-refusal--illustrated {
  flex-direction: column;
  align-items: center;
  text-align: center;
  .pk-refusal__details { text-align: left; }
  .pk-refusal__actions { justify-content: center; }
}
.pk-refusal__illus { align-self: center; }
.pk-refusal__icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--td-error-color-light);
  color: var(--td-error-color);
  font-size: var(--app-text-2xl);

  .pk-refusal--inline & { width: 28px; height: 28px; font-size: var(--app-text-xl); }
}

.pk-refusal__body { min-width: 0; flex: 1; }
.pk-refusal__title { color: var(--td-error-color); font-size: var(--app-text-lg); font-weight: 600; line-height: 22px; }
.pk-refusal__message { margin-top: 4px; color: var(--td-text-color-secondary); font-size: var(--app-text-md); line-height: 20px; overflow-wrap: anywhere; }
.pk-refusal__details {
  margin: 8px 0 0;
  padding-left: 18px;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 18px;
  overflow-wrap: anywhere;
}
.pk-refusal__actions { margin-top: 12px; display: flex; gap: 8px; flex-wrap: wrap; }
</style>
