<template>
  <div class="resource-toolbar gs-ui" :class="{ 'resource-toolbar-compact': hideScopes }">
    <div v-if="!hideScopes" class="scope-filters">
      <div class="category-tabs" role="group" :aria-label="$t('listSpaceSidebar.all')">
        <button v-for="item in scopes" :key="item.value" type="button"
          :aria-pressed="modelValue === item.value" @click="$emit('update:modelValue', item.value)">
          {{ item.label }}
          <span v-if="item.count !== undefined" class="scope-count">{{ item.count }}</span>
        </button>
      </div>
      <div v-if="mode === 'resource' && spaceOptions.length" class="space-filter flex items-center gap-1">
        <GsSearchSelect :model-value="selectedSpace" :options="spaceOptions" class="h-8 min-w-0 flex-1"
          :placeholder="$t('listSpaceSidebar.spaces')" :aria-label="$t('listSpaceSidebar.spaces')"
          @update:model-value="(value: string) => $emit('update:modelValue', String(value || 'all'))">
          <template #prefix>
            <ResourceIcon type="organization" :size="16" :class="{ 'space-filter-icon-active': !!selectedSpace }" />
          </template>
        </GsSearchSelect>
        <Button v-if="selectedSpace" variant="ghost" size="icon-sm" :aria-label="$t('common.clear')"
          @click="$emit('update:modelValue', 'all')">
          <XIcon />
        </Button>
      </div>
    </div>
    <GsSearchInput :model-value="query" class="search-input h-8" :placeholder="$t('menu.search')"
      @update:model-value="(value: string) => $emit('update:query', String(value ?? ''))" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOrganizationStore } from '@/stores/organization'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { XIcon } from '@lucide/vue'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{
  modelValue: string
  query: string
  mode?: 'resource' | 'organization'
  hideScopes?: boolean
  countAll?: number
  countMine?: number
  countFavorites?: number
  countRecents?: number
  countCreated?: number
  countJoined?: number
  countByOrg?: Record<string, number>
}>(), { mode: 'resource', hideScopes: false, countByOrg: () => ({}) })
defineEmits<{
  'update:modelValue': [value: string]
  'update:query': [value: string]
}>()
const { t } = useI18n()
const orgStore = useOrganizationStore()
const scopes = computed(() => props.mode === 'organization' ? [
  { value: 'all', label: t('listSpaceSidebar.all'), count: props.countAll },
  { value: 'created', label: t('organization.createdByMe'), count: props.countCreated },
  { value: 'joined', label: t('organization.joinedByMe'), count: props.countJoined },
] : [
  { value: 'all', label: t('listSpaceSidebar.all'), count: props.countAll },
  { value: 'favorites', label: t('listSpaceSidebar.favorites'), count: props.countFavorites },
  { value: 'recents', label: t('listSpaceSidebar.recents'), count: props.countRecents },
  { value: 'mine', label: t('listSpaceSidebar.workspace'), count: props.countMine },
])
const selectedSpace = computed(() => scopes.value.some(s => s.value === props.modelValue) ? '' : props.modelValue)
const spaceOptions = computed(() => (orgStore.organizations || [])
  .filter(org => (props.countByOrg[org.id] ?? 0) > 0 || org.id === selectedSpace.value)
  .map(org => ({ label: org.name, value: org.id })))
onMounted(() => { if (!props.hideScopes) orgStore.fetchOrganizations() })
</script>

<style scoped lang="less">
@import (reference) '@/components/css/artifact-filter-tabs.less';
.resource-toolbar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--app-space-3);
  padding-bottom: var(--app-space-3);
  border-bottom: 1px solid var(--td-component-stroke);
}
.scope-filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--app-space-3);
  min-width: 0;
}
// 与右侧 32px 的下拉框、搜索框同高：3px 内边距 × 2 + 26px 按钮
.category-tabs {
  .artifact-filter-tabs();
  button { display: inline-flex; align-items: center; height: 26px; padding: 0 12px; }
}
.scope-count { margin-left: 5px; font-size: var(--app-text-xs); font-variant-numeric: tabular-nums; }
.space-filter { width: 180px; }
.space-filter-icon-active { color: var(--td-brand-color); }
.search-input { width: 260px; max-width: 100%; margin-left: auto; }
.resource-toolbar-compact {
  max-width: 100%;
  padding-bottom: 0;
  border-bottom: 0;
}
@media (max-width: 720px) {
  .search-input { width: 100%; }
  .space-filter { max-width: 100%; }
}
</style>
