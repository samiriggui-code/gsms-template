<template>
  <EspaceIaGuide :title="t('espaceIa.organizations.title')" :intro="t('espaceIa.organizations.intro')"
    icon="usergroup" storage-key="organizations">
    <ul class="eia-cases">
      <li v-for="item in CASES" :key="item.key" class="eia-case">
        <span class="eia-case__badge" aria-hidden="true"><AppIcon :name="item.icon" :size="16" /></span>
        <div class="eia-case__text">
          <h4 class="eia-case__title">{{ t(`espaceIa.organizations.cases.${item.key}.title`) }}</h4>
          <p class="eia-case__desc">{{ t(`espaceIa.organizations.cases.${item.key}.desc`) }}</p>
        </div>
      </li>
    </ul>
    <div class="eia-steps">
      <h4 class="eia-steps__title">{{ t('espaceIa.organizations.steps.title') }}</h4>
      <ol class="eia-steps__list">
        <li v-for="step in STEPS" :key="step">{{ t(`espaceIa.organizations.steps.${step}`) }}</li>
      </ol>
    </div>
    <p class="eia-note">
      <AppIcon name="lock-on" :size="14" aria-hidden="true" />
      <span>{{ t('espaceIa.organizations.note') }}</span>
    </p>
  </EspaceIaGuide>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
/** Espaces partagés expliqués simplement ; la page garde son fonctionnement. */
import { useI18n } from 'vue-i18n'
import EspaceIaGuide from './EspaceIaGuide.vue'

const { t } = useI18n()
const CASES = [
  { key: 'multiSite', icon: 'shop-1' },
  { key: 'consultant', icon: 'user-talk' },
  { key: 'partner', icon: 'folder-shared' },
] as const
const STEPS = ['create', 'invite', 'share'] as const
</script>

<style scoped lang="less">
.eia-cases {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr));
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.eia-case {
  display: flex;
  gap: 10px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-container);
}

.eia-case__badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: var(--app-radius-sm);
  background: color-mix(in srgb, var(--td-brand-color) 14%, transparent);
  color: var(--td-brand-color);
}

.eia-case__text { display: flex; flex-direction: column; gap: 4px; min-width: 0; }

.eia-case__title,
.eia-steps__title {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}

.eia-case__desc,
.eia-steps__list,
.eia-note {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.eia-steps { display: flex; flex-direction: column; gap: 4px; }
.eia-steps__list { display: flex; flex-direction: column; gap: 4px; padding-left: 20px; }

.eia-note {
  display: flex;
  align-items: flex-start;
  gap: 6px;

  svg { flex-shrink: 0; margin-top: 2px; color: var(--td-brand-color); }
}
</style>
