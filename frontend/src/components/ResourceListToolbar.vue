<template>
  <div class="resource-toolbar gs-ui" :class="{ 'resource-toolbar-compact': hideScopes }">
    <div v-if="!hideScopes" class="scope-filters">
      <ToggleGroup type="single" :model-value="modelValue" :aria-label="$t('listSpaceSidebar.all')" :spacing="0.5"
        class="max-w-full flex-wrap rounded-lg bg-muted p-0.75" @update:model-value="onScopeChange">
        <ToggleGroupItem v-for="item in scopes" :key="item.value" :value="item.value"
          class="h-[26px] rounded-md px-3 font-normal text-muted-foreground hover:bg-transparent hover:text-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm">
          {{ item.label }}
          <span v-if="item.count !== undefined" class="text-xs tabular-nums">{{ item.count }}</span>
        </ToggleGroupItem>
      </ToggleGroup>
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
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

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
const emit = defineEmits<{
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
// Le ToggleGroup peut être vidé (clic sur le filtre actif) : on ignore la valeur vide.
function onScopeChange(value: unknown) {
  if (typeof value === 'string' && value) emit('update:modelValue', value)
}
onMounted(() => { if (!props.hideScopes) orgStore.fetchOrganizations() })
</script>

<style scoped lang="less">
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
