<template>
  <div class="memory-workspace-settings">
    <div class="section-header">
      <h2>{{ t('memoryWorkspaceSettings.title') }}</h2>
      <p class="section-description">{{ t('memoryWorkspaceSettings.description') }}</p>
    </div>

    <!-- The switch defaults to off because memory retains what users say
         across sessions. That makes the feature easy to miss, so the intro
         states plainly what turning it on does. -->
    <div class="intro">
      <AppIcon name="info-circle" class="intro-icon" />
      <div>
        <p class="intro-title">{{ t('memoryWorkspaceSettings.introTitle') }}</p>
        <p class="intro-desc">{{ t('memoryWorkspaceSettings.introDescription') }}</p>
      </div>
    </div>

    <div class="settings-group">
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.enableLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.enableDescription') }}</p>
        </div>
        <div class="setting-control">
          <Switch v-model="config.enabled" :disabled="!canEdit" @update:model-value="debouncedSave" />
        </div>
      </div>

      <div v-if="config.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.writeModeLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.writeModeDescription') }}</p>
          <p class="desc hint">
            {{
              config.write_mode === 'auto'
                ? t('memoryWorkspaceSettings.writeModeAutoHint')
                : t('memoryWorkspaceSettings.writeModeExplicitHint')
            }}
          </p>
        </div>
        <div class="setting-control">
          <ToggleGroup type="single" variant="outline" size="sm" :model-value="config.write_mode" :disabled="!canEdit" @update:model-value="(v) => { if (v) { config.write_mode = v as typeof config.write_mode; debouncedSave(); } }">
            <ToggleGroupItem value="explicit_only" class="px-3">
              {{ t('memoryWorkspaceSettings.writeModeExplicit') }}
            </ToggleGroupItem>
            <ToggleGroupItem value="auto" class="px-3">
              {{ t('memoryWorkspaceSettings.writeModeAuto') }}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
      </div>

      <div v-if="config.enabled && config.write_mode === 'auto'" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.extractModelLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.extractModelDescription') }}</p>
        </div>
        <div class="setting-control" style="min-width: 280px">
          <ModelSelector
            model-type="KnowledgeQA"
            :selected-model-id="config.extract_model_id"
            :disabled="!canEdit"
            @update:selected-model-id="handleModelChange"
            @add-model="handleAddModel('chat')"
          />
        </div>
      </div>

      <div v-if="config.enabled && config.write_mode === 'auto'" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.extractDelayLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.extractDelayDescription') }}</p>
        </div>
        <div class="setting-control">
          <div class="flex items-center gap-2"><NumberField v-model="config.extract_delay_seconds" :min="5" :max="3600" :step="15" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField><span class="text-sm text-muted-foreground">s</span></div>
        </div>
      </div>

      <div v-if="config.enabled && config.write_mode === 'auto'" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.extractMinIntervalLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.extractMinIntervalDescription') }}</p>
        </div>
        <div class="setting-control">
          <div class="flex items-center gap-2"><NumberField v-model="config.extract_min_interval_seconds" :min="0" :max="86400" :step="60" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField><span class="text-sm text-muted-foreground">s</span></div>
        </div>
      </div>

      <div v-if="config.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.vectorRecallLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.vectorRecallDescription') }}</p>
        </div>
        <div class="setting-control">
          <Switch v-model="config.vector_recall" :disabled="!canEdit" @update:model-value="debouncedSave" />
        </div>
      </div>

      <div v-if="config.enabled && config.vector_recall" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.embeddingModelLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.embeddingModelDescription') }}</p>
        </div>
        <div class="setting-control" style="min-width: 280px">
          <ModelSelector
            model-type="Embedding"
            :selected-model-id="config.embedding_model_id"
            :disabled="!canEdit"
            :clearable="true"
            @update:selected-model-id="handleEmbeddingModelChange"
            @add-model="handleAddModel('embedding')"
          />
        </div>
      </div>

      <div v-if="config.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.conditioningLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.conditioningDescription') }}</p>
        </div>
        <div class="setting-control">
          <Switch v-model="config.retrieval_conditioning" :disabled="!canEdit" @update:model-value="debouncedSave" />
        </div>
      </div>

      <div v-if="config.enabled && config.write_mode === 'auto'" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.interestThresholdLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.interestThresholdDescription') }}</p>
        </div>
        <div class="setting-control">
          <NumberField v-model="config.interest_threshold" :min="1" :max="20" :step="1" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
        </div>
      </div>

      <div v-if="config.enabled && config.write_mode === 'auto'" class="setting-row instructions-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.instructionsLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.instructionsDescription') }}</p>
        </div>
        <div class="setting-control instructions-control">
          <Textarea v-model="config.extract_instructions" rows="3" :maxlength="1000" :disabled="!canEdit" :placeholder="t('memoryWorkspaceSettings.instructionsPlaceholder')" @blur="debouncedSave" class="max-h-[192px]" />
        </div>
      </div>

      <div v-if="config.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('memoryWorkspaceSettings.maxItemsLabel') }}</label>
          <p class="desc">{{ t('memoryWorkspaceSettings.maxItemsDescription') }}</p>
        </div>
        <div class="setting-control">
          <NumberField v-model="config.max_items" :min="10" :max="2000" :step="10" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
        </div>
      </div>
    </div>

    <!-- Shared memory: every scope is configured on its own, so a workspace can
         run personal memory only, shared memory only, or any mix. -->
    <template v-if="config.enabled">
      <div class="section-header shared-header">
        <h3>{{ t('sharedMemory.title') }}</h3>
        <p class="section-description">{{ t('sharedMemory.description') }}</p>
      </div>

      <div class="settings-group">
        <div v-for="scope in sharedScopes" :key="scope" class="scope-block">
          <div class="setting-row">
            <div class="setting-info">
              <label>{{ t(`sharedMemory.scopes.${scope}`) }}</label>
              <p class="desc">{{ t(`sharedMemory.scopeDescriptions.${scope}`) }}</p>
              <p class="desc hint">{{ t(`sharedMemory.modeHints.${config.scopes[scope].mode}`) }}</p>
            </div>
            <div class="setting-control">
              <ToggleGroup type="single" variant="outline" size="sm" :model-value="config.scopes[scope].mode" :disabled="!canEdit" @update:model-value="(v) => { if (v) { config.scopes[scope].mode = v as MemoryScopeMode; debouncedSave(); } }">
                <ToggleGroupItem value="off" class="px-3">{{ t('sharedMemory.modes.off') }}</ToggleGroupItem>
                <ToggleGroupItem value="explicit_only" class="px-3">{{ t('sharedMemory.modes.explicit_only') }}</ToggleGroupItem>
                <ToggleGroupItem value="auto" class="px-3">{{ t('sharedMemory.modes.auto') }}</ToggleGroupItem>
              </ToggleGroup>
            </div>
          </div>
          <template v-if="config.scopes[scope].mode !== 'off'">
            <div class="setting-row sub-row">
              <div class="setting-info">
                <label>{{ t('sharedMemory.approvalLabel') }}</label>
                <p class="desc">{{ t('sharedMemory.approvalDescription') }}</p>
              </div>
              <div class="setting-control">
                <Switch v-model="config.scopes[scope].require_approval" :disabled="!canEdit" @update:model-value="debouncedSave" />
              </div>
            </div>
            <div class="setting-row sub-row">
              <div class="setting-info">
                <label>{{ t('sharedMemory.maxItemsLabel') }}</label>
                <p class="desc">{{ t('sharedMemory.maxItemsDescription') }}</p>
              </div>
              <div class="setting-control">
                <NumberField v-model="config.scopes[scope].max_items" :min="10" :max="5000" :step="50" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
              </div>
            </div>
            <div class="setting-row sub-row">
              <div class="setting-info">
                <label>{{ t('sharedMemory.recallLabel') }}</label>
                <p class="desc">{{ t('sharedMemory.recallDescription') }}</p>
              </div>
              <div class="setting-control">
                <NumberField v-model="config.scopes[scope].recall_max_items" :min="1" :max="20" :step="1" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- Layer 2: project briefs and automatic themes, each turned on separately. -->
      <div class="section-header shared-header">
        <h3>{{ t('memoryLayer2.settingsTitle') }}</h3>
        <p class="section-description">{{ t('memoryLayer2.settingsDescription') }}</p>
      </div>
      <div class="settings-group">
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer2.projectsLabel') }}</label>
            <p class="desc">{{ t('memoryLayer2.projectsHint') }}</p>
          </div>
          <div class="setting-control">
            <Switch v-model="config.projects.enabled" :disabled="!canEdit" @update:model-value="debouncedSave" />
          </div>
        </div>
        <div v-if="config.projects.enabled" class="setting-row sub-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer2.autoUpdateLabel') }}</label>
            <p class="desc">{{ t('memoryLayer2.autoUpdateHint') }}</p>
          </div>
          <div class="setting-control">
            <Switch v-model="config.projects.auto_update" :disabled="!canEdit" @update:model-value="debouncedSave" />
          </div>
        </div>
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer2.themesLabel') }}</label>
            <p class="desc">{{ t('memoryLayer2.themesHint') }}</p>
          </div>
          <div class="setting-control">
            <Switch v-model="config.themes.enabled" :disabled="!canEdit" @update:model-value="debouncedSave" />
          </div>
        </div>
        <template v-if="config.themes.enabled">
          <div class="setting-row sub-row">
            <div class="setting-info">
              <label>{{ t('memoryLayer2.maxThemesLabel') }}</label>
              <p class="desc">{{ t('memoryLayer2.maxThemesHint') }}</p>
            </div>
            <div class="setting-control">
              <NumberField v-model="config.themes.max_themes" :min="1" :max="30" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
            </div>
          </div>
          <div class="setting-row sub-row">
            <div class="setting-info">
              <label>{{ t('memoryLayer2.rebuildHoursLabel') }}</label>
              <p class="desc">{{ t('memoryLayer2.rebuildHoursHint') }}</p>
            </div>
            <div class="setting-control">
              <div class="flex items-center gap-2"><NumberField v-model="config.themes.rebuild_hours" :min="1" :max="720" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField><span class="text-sm text-muted-foreground">h</span></div>
            </div>
          </div>
        </template>
        <div v-if="config.projects.enabled || config.themes.enabled" class="setting-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer2.sceneModelLabel') }}</label>
            <p class="desc">{{ t('memoryLayer2.sceneModelHint') }}</p>
          </div>
          <div class="setting-control" style="min-width: 280px">
            <ModelSelector
              model-type="KnowledgeQA"
              :selected-model-id="config.scene_model_id"
              :disabled="!canEdit"
              :clearable="true"
              @update:selected-model-id="handleSceneModelChange"
              @add-model="handleAddModel('chat')"
            />
          </div>
        </div>
      </div>

      <!-- Layer 3: each person's long-term profile and the team's operating doctrine. -->
      <div class="section-header shared-header">
        <h3>{{ t('memoryLayer3.settingsTitle') }}</h3>
        <p class="section-description">{{ t('memoryLayer3.settingsDescription') }}</p>
      </div>
      <div class="settings-group">
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer3.personalLabel') }}</label>
            <p class="desc">{{ t('memoryLayer3.personalHint') }}</p>
          </div>
          <div class="setting-control">
            <Switch v-model="config.persona.enabled" :disabled="!canEdit" @update:model-value="debouncedSave" />
          </div>
        </div>
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer3.teamLabel') }}</label>
            <p class="desc">{{ t('memoryLayer3.teamHint') }}</p>
            <p v-if="config.scopes.workspace.mode === 'off'" class="desc warn">{{ t('memoryLayer3.teamNeedsScope') }}</p>
          </div>
          <div class="setting-control">
            <Switch v-model="config.persona.team" :disabled="!canEdit || config.scopes.workspace.mode === 'off'" @update:model-value="debouncedSave" />
          </div>
        </div>
        <div v-if="config.persona.enabled || config.persona.team" class="setting-row sub-row">
          <div class="setting-info">
            <label>{{ t('memoryLayer3.minNewNotesLabel') }}</label>
            <p class="desc">{{ t('memoryLayer3.minNewNotesHint') }}</p>
          </div>
          <div class="setting-control">
            <NumberField v-model="config.persona.min_new_notes" :min="1" :max="200" :disabled="!canEdit" @update:model-value="debouncedSave">
<NumberFieldContent>
<NumberFieldDecrement />
<NumberFieldInput />
<NumberFieldIncrement />
</NumberFieldContent>
</NumberField>
          </div>
        </div>
      </div>

      <div v-if="config.projects.enabled && canEdit" class="manager-block">
        <MemoryProjectsManager />
      </div>

      <MemoryPersonaPanel
        v-if="config.persona.team && config.scopes.workspace.mode !== 'off' && canEdit"
        team
      />

      <MemoryThemesPanel
        v-if="config.themes.enabled && config.scopes.workspace.mode !== 'off' && canEdit"
        team
      />

      <div v-if="enabledSharedScopes.length > 0 && canEdit" class="manager-block">
        <div class="section-header shared-header">
          <h3>{{ t('sharedMemory.managerTitle') }}</h3>
          <p class="section-description">{{ t('sharedMemory.managerDescription') }}</p>
        </div>
        <SharedMemoryManager :scopes="enabledSharedScopes" />
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { NumberField, NumberFieldContent, NumberFieldDecrement, NumberFieldIncrement, NumberFieldInput } from '@/components/ui/number-field'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelSelector from '@/components/ModelSelector.vue'
import SharedMemoryManager from '@/views/settings/SharedMemoryManager.vue'
import MemoryProjectsManager from '@/views/settings/MemoryProjectsManager.vue'
import MemoryThemesPanel from '@/views/settings/MemoryThemesPanel.vue'
import MemoryPersonaPanel from '@/views/settings/MemoryPersonaPanel.vue'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import {
  getTenantMemoryConfig,
  updateTenantMemoryConfig,
  type MemoryConfig,
  type MemoryPersonaPolicy,
  type MemoryProjectsPolicy,
  type MemoryScopeMode,
  type MemoryScopePolicy,
  type MemoryThemesPolicy,
  type SharedMemoryScope,
} from '@/api/memory'

const { t } = useI18n()
const authStore = useAuthStore()
const uiStore = useUIStore()

const sharedScopes: SharedMemoryScope[] = ['workspace', 'agent']

const defaultScopePolicy = (): MemoryScopePolicy => ({
  mode: 'off',
  require_approval: true,
  max_items: 300,
  recall_max_items: 5,
  recall_rune_budget: 800,
})

const defaultProjects = (): MemoryProjectsPolicy => ({ enabled: false, auto_update: true, brief_rune_budget: 1500 })
const defaultThemes = (): MemoryThemesPolicy => ({
  enabled: false,
  max_themes: 8,
  rebuild_hours: 24,
  recall_max_themes: 2,
})

const defaultPersona = (): MemoryPersonaPolicy => ({ enabled: false, team: false, min_new_notes: 10 })

const config = reactive<
  MemoryConfig & {
    scopes: Record<SharedMemoryScope, MemoryScopePolicy>
    projects: MemoryProjectsPolicy
    themes: MemoryThemesPolicy
    persona: MemoryPersonaPolicy
    scene_model_id: string
  }
>({
  enabled: false,
  write_mode: 'explicit_only',
  extract_model_id: '',
  max_items: 200,
  extract_delay_seconds: 90,
  extract_min_interval_seconds: 300,
  extract_instructions: '',
  interest_threshold: 3,
  retrieval_conditioning: true,
  embedding_model_id: '',
  vector_recall: true,
  scopes: { workspace: defaultScopePolicy(), agent: defaultScopePolicy() },
  projects: defaultProjects(),
  themes: defaultThemes(),
  persona: defaultPersona(),
  scene_model_id: '',
})

const enabledSharedScopes = computed(() => sharedScopes.filter((s) => config.scopes[s].mode !== 'off'))
const isInitializing = ref(true)

const canEdit = computed(() => authStore.hasRole('admin'))

const loadConfig = async () => {
  try {
    const response = await getTenantMemoryConfig()
    if (response.data) {
      config.enabled = response.data.enabled ?? false
      config.write_mode = response.data.write_mode === 'auto' ? 'auto' : 'explicit_only'
      config.extract_model_id = response.data.extract_model_id || ''
      config.max_items = response.data.max_items || 200
      config.extract_delay_seconds = response.data.extract_delay_seconds || 90
      config.extract_min_interval_seconds = response.data.extract_min_interval_seconds || 300
      config.extract_instructions = response.data.extract_instructions || ''
      config.interest_threshold = response.data.interest_threshold || 3
      config.retrieval_conditioning = response.data.retrieval_conditioning !== false
      config.embedding_model_id = response.data.embedding_model_id || ''
      config.vector_recall = response.data.vector_recall !== false
      for (const scope of sharedScopes) {
        config.scopes[scope] = { ...defaultScopePolicy(), ...(response.data.scopes?.[scope] || {}) }
      }
      config.projects = { ...defaultProjects(), ...(response.data.projects || {}) }
      config.themes = { ...defaultThemes(), ...(response.data.themes || {}) }
      config.persona = { ...defaultPersona(), ...(response.data.persona || {}) }
      config.scene_model_id = response.data.scene_model_id || ''
    }
  } catch (error: any) {
    console.error('Failed to load memory config:', error)
  } finally {
    // Give the switches a tick to settle so binding the loaded values does not
    // immediately fire a save.
    setTimeout(() => {
      isInitializing.value = false
    }, 100)
  }
}

const saveConfig = async () => {
  try {
    await updateTenantMemoryConfig({
      ...config,
      scopes: { ...config.scopes },
      projects: { ...config.projects },
      themes: { ...config.themes },
      persona: { ...config.persona },
    })
    toast.success(t('memoryWorkspaceSettings.toasts.saveSuccess'))
  } catch (error: any) {
    toast.error(
      t('memoryWorkspaceSettings.toasts.saveFailed', { message: error?.message || '' }),
    )
  }
}

let saveTimer: number | null = null
const debouncedSave = () => {
  if (isInitializing.value || !canEdit.value) return
  if (saveTimer) clearTimeout(saveTimer)
  saveTimer = window.setTimeout(() => {
    saveConfig().catch(() => {})
  }, 500)
}

const handleModelChange = (modelId: string) => {
  config.extract_model_id = modelId
  debouncedSave()
}

const handleSceneModelChange = (modelId: string) => {
  config.scene_model_id = modelId || ''
  debouncedSave()
}

const handleEmbeddingModelChange = (modelId: string) => {
  config.embedding_model_id = modelId || ''
  debouncedSave()
}

const handleAddModel = (subSection: 'chat' | 'embedding') => {
  uiStore.openSettings('models', subSection)
  window.dispatchEvent(
    new CustomEvent('settings-nav', { detail: { section: 'models', subsection: subSection } }),
  )
}

onMounted(loadConfig)
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.memory-workspace-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 8px;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
}

.intro-icon {
  color: var(--td-brand-color);
  margin-top: 2px;
  flex-shrink: 0;
}

.intro-title {
  margin: 0 0 4px 0;
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.intro-desc {
  margin: 0;
  font-size: var(--app-text-md);
  line-height: 1.6;
  color: var(--td-text-color-secondary);
}

.settings-group {
  display: flex;
  flex-direction: column;
}

.setting-row {
  .setting-row();
}

.setting-info {
  .setting-info();

  .warn {
    margin-top: 4px !important;
    color: var(--td-warning-color);
  }

  .hint {
    margin-top: 4px !important;
    color: var(--td-text-color-placeholder);
  }
}

.setting-control {
  .setting-control();
}

// The custom prompt needs room to read, so this row stacks instead of putting a
// paragraph of rules into a narrow right-hand column.
.instructions-row {
  flex-direction: column;
  align-items: stretch;

  .setting-info {
    max-width: 100%;
    padding-right: 0;
    margin-bottom: 10px;
  }
}

.shared-header {
  margin-top: 24px;

  h3 {
    margin: 0 0 4px;
    font-size: var(--app-text-lg);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }
}

.scope-block + .scope-block {
  border-top: 1px solid var(--td-component-stroke);
}

.sub-row {
  padding-left: 16px;
}

.manager-block {
  margin-top: 8px;
}

.instructions-control {
  width: 100%;
  justify-content: stretch;
}
</style>
