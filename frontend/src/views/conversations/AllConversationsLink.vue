<template>
  <router-link to="/platform/conversations" class="all-conversations">{{ t('conversations.toutes') }}</router-link>
</template>

<script setup lang="ts">
/** Lien placé sous la liste courte de la barre latérale (components/menu.vue). */
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<style scoped lang="less">
.all-conversations {
  display: block;
  margin: 4px 2px 8px;
  padding: 6px 8px;
  border-radius: var(--app-radius-sm);
  color: var(--td-brand-color);
  font-size: var(--app-text-sm);
  line-height: 18px;
  text-decoration: none;
  &:hover { background: var(--td-bg-color-container-hover); }
  &:focus-visible { outline: 2px solid var(--td-brand-color); outline-offset: 2px; }
}
</style>
