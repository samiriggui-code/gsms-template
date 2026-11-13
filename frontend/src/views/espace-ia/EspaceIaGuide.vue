<template>
  <section class="eia-guide gs-ui" :class="{ 'is-collapsed': collapsed }" :aria-labelledby="headId">
    <div class="eia-guide__bar">
      <h3 :id="headId" class="eia-guide__title">
        <AppIcon :name="icon" :size="16" class="eia-guide__icon" aria-hidden="true" />
        <span>{{ title }}</span>
      </h3>
      <button type="button" class="eia-guide__toggle" :aria-expanded="!collapsed" :aria-controls="bodyId"
        @click="toggle">
        {{ collapsed ? t('espaceIa.guide.show') : t('espaceIa.guide.hide') }}
        <AppIcon :name="collapsed ? 'chevron-down' : 'chevron-up'" :size="14" aria-hidden="true" />
      </button>
    </div>
    <div v-show="!collapsed" :id="bodyId" class="eia-guide__body">
      <p v-if="intro" class="eia-guide__intro">{{ intro }}</p>
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
/**
 * Encadré d'aide des pages de l'Espace IA (palette de l'application : jetons --td-* et --app-*). Replié ou
 * déplié selon le dernier choix de la personne sur ce navigateur ; sans stockage, il reste déplié.
 */
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{
  title: string
  intro?: string
  icon?: string
  /** Clé de mémorisation du repli, propre à la page. */
  storageKey: string
}>(), { intro: '', icon: 'info-circle' })

const { t } = useI18n()
const uid = Math.random().toString(36).slice(2, 9)
const headId = `eia-guide-${uid}`
const bodyId = `eia-guide-body-${uid}`
const key = `espaceIa.guide.${props.storageKey}`

const readCollapsed = () => {
  try { return localStorage.getItem(key) === 'collapsed' } catch { return false }
}
const collapsed = ref(readCollapsed())

function toggle() {
  collapsed.value = !collapsed.value
  try {
    if (collapsed.value) localStorage.setItem(key, 'collapsed')
    else localStorage.removeItem(key)
  } catch { /* stockage indisponible : le choix vaut pour cette visite */ }
}
</script>

<style scoped lang="less">
.eia-guide {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
  margin-bottom: 12px;
  padding: 12px 14px;
  border: 1px solid color-mix(in srgb, var(--td-brand-color) 28%, var(--td-component-stroke));
  border-left: 3px solid var(--td-brand-color);
  border-radius: var(--app-radius-lg);
  background: color-mix(in srgb, var(--td-brand-color) 5%, var(--td-bg-color-container));
  color: var(--td-text-color-primary);

  &.is-collapsed { gap: 0; padding-block: 8px; }
}

.eia-guide__bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.eia-guide__title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  margin: 0;
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}

.eia-guide__icon { flex-shrink: 0; color: var(--td-brand-color); }

.eia-guide__toggle {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  min-height: 32px;
  padding: 0 8px;
  border: 0;
  border-radius: var(--app-radius-sm);
  background: transparent;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  cursor: pointer;

  &:hover { background: var(--td-bg-color-container-hover); color: var(--td-text-color-primary); }
  &:focus-visible { outline: 2px solid var(--td-brand-color); outline-offset: 2px; }
}

.eia-guide__body { display: flex; flex-direction: column; gap: 10px; min-width: 0; }

.eia-guide__intro {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-base);
  line-height: 20px;
}
</style>
