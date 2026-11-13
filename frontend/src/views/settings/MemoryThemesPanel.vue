<template>
  <div v-if="visible" class="themes-panel">
    <div class="themes-header">
      <div>
        <h3>{{ team ? t('memoryLayer2.teamThemesTitle') : t('memoryLayer2.themesTitle') }}</h3>
        <p class="desc">{{ t('memoryLayer2.themesDescription') }}</p>
      </div>
      <Button variant="outline" size="sm" :disabled="(!enabled) || (rebuilding)" @click="rebuild"><Spinner v-if="rebuilding" /><AppIcon v-else name="refresh" />
        
        {{ t('memoryLayer2.regroup') }}
      </Button>
    </div>
    <div class="relative">
      <p v-if="!loading && themes.length === 0" class="desc empty">{{ t('memoryLayer2.themesEmpty') }}</p>
      <div v-else class="theme-grid">
        <div v-for="theme in themes" :key="theme.id" class="theme-card">
          <div class="theme-title">
            <span>{{ theme.title }}</span>
            <Badge variant="secondary">{{ t('memoryLayer2.notesCount', { count: theme.item_count }) }}</Badge>
          </div>
          <p class="theme-summary">{{ theme.summary }}</p>
        </div>
      </div>
    <div v-if="loading" class="absolute inset-0 z-[1] grid place-items-center bg-background/60"><Spinner /></div></div>
  </div>
</template>

<script setup lang="ts">
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getTenantMemoryConfig,
  listMemoryThemes,
  listTeamMemoryThemes,
  rebuildMemoryThemes,
  rebuildTeamMemoryThemes,
  type MemoryTheme,
} from '@/api/memory'

const props = defineProps<{
  /** Team scope themes (admins) instead of the caller's own. */
  team?: boolean
}>()

const { t } = useI18n()
const themes = ref<MemoryTheme[]>([])
const enabled = ref(false)
const loading = ref(true)
const rebuilding = ref(false)

// Shown when themes are on, or when some were built before they were turned off.
const visible = computed(() => enabled.value || themes.value.length > 0)

async function load() {
  loading.value = true
  try {
    const [cfg, list] = await Promise.all([
      getTenantMemoryConfig().catch(() => null),
      props.team ? listTeamMemoryThemes() : listMemoryThemes(),
    ])
    enabled.value = !!(cfg?.data?.enabled && cfg?.data?.themes?.enabled)
    themes.value = list.data || []
  } catch {
    themes.value = []
  } finally {
    loading.value = false
  }
}

async function rebuild() {
  rebuilding.value = true
  try {
    await (props.team ? rebuildTeamMemoryThemes() : rebuildMemoryThemes())
    toast.success(t('memoryLayer2.regroupQueued'))
  } catch (err: any) {
    toast.error(err?.message || t('memoryLayer2.genericError'))
  } finally {
    rebuilding.value = false
  }
}

onMounted(load)
defineExpose({ reload: load })
</script>

<style lang="less" scoped>
.themes-panel {
  margin: 8px 0 16px;
}

.themes-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
  // 390 px : le bouton « Regrouper maintenant » passe sous le titre au lieu d'être coupé.
  flex-wrap: wrap;

  > :first-child { flex: 1 1 220px; min-width: 0; }
  > button { flex-shrink: 0; }

  h3 {
    margin: 0 0 4px;
    font-size: var(--app-text-base);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }
}

.desc {
  margin: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);

  &.empty {
    color: var(--td-text-color-placeholder);
  }
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}

.theme-card {
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-lg);
  background: var(--td-bg-color-container);
}

.theme-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-weight: 600;
  margin-bottom: 6px;
}

.theme-summary {
  margin: 0;
  font-size: var(--app-text-sm);
  line-height: 1.55;
  color: var(--td-text-color-secondary);
}
</style>
