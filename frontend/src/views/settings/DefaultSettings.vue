<template>
  <div class="gs-ui default-settings">
    <div class="section-header">
      <h2>{{ t('defaultSettings.title') }}</h2>
      <p class="section-description">{{ t('defaultSettings.description') }}</p>
    </div>

    <div class="intro">
      <AppIcon name="info-circle" class="intro-icon" />
      <div>
        <p class="intro-title">{{ t('defaultSettings.introTitle') }}</p>
        <p class="intro-desc">{{ t('defaultSettings.introDescription') }}</p>
        <p v-if="!canEdit" class="intro-desc readonly">{{ t('defaultSettings.readOnly') }}</p>
      </div>
    </div>

    <h3 class="group-title">{{ t('defaultSettings.modelGroup') }}</h3>
    <Alert v-if="settingsLoadFailed" variant="destructive">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-2">
        <span>{{ t('defaultSettings.loadFailed') }}</span>
        <Button variant="ghost" @click="loadSettings">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>
    <div class="settings-group">
      <div v-for="slot in modelSlots" :key="slot.field" class="setting-row">
        <div class="setting-info">
          <label>{{ t(`defaultSettings.slots.${slot.key}.label`) }}</label>
          <p class="desc">{{ t(`defaultSettings.slots.${slot.key}.description`) }}</p>
          <p v-if="settingsLoaded" class="desc hint" :class="{ warn: effective[slot.field].stale || effective[slot.field].source === 'none' }">
            {{ effectiveHint(slot, effective[slot.field]) }}
          </p>
        </div>
        <div class="setting-control model-control">
          <ModelSelector
            :model-type="slot.type"
            :selected-model-id="settings[slot.field]"
            :disabled="!canEdit || saving || !settingsLoaded"
            :all-models="models"
            :clearable="true"
            :placeholder="slotPlaceholder(slot)"
            @update:selected-model-id="(id: string) => onModelChange(slot.field, id)"
            @add-model="openModels(slot.type)"
          />
        </div>
      </div>
    </div>

    <h3 class="group-title">{{ t('defaultSettings.voiceGroup') }}</h3>
    <p class="group-desc">{{ t('defaultSettings.voice.intro') }}</p>
    <div class="settings-group">
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('defaultSettings.voice.dictation.label') }}</label>
          <p class="desc">{{ t('defaultSettings.voice.dictation.description') }}</p>
          <p v-if="settingsLoaded && voice.dictation && effective.asr_model_id.source === 'none'" class="desc hint warn">
            {{ t('defaultSettings.voice.dictation.noModel') }}
          </p>
        </div>
        <div class="setting-control">
          <Switch :model-value="voice.dictation" :disabled="!canEdit || saving || !settingsLoaded" @update:model-value="(v: boolean) => onVoiceChange('dictation', v)" />
        </div>
      </div>
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('defaultSettings.voice.language.label') }}</label>
          <p class="desc">{{ t('defaultSettings.voice.language.description') }}</p>
        </div>
        <div class="setting-control model-control">
          <GsSelect :model-value="voice.language" :options="voiceLanguageOptions" :disabled="!canEdit || saving || !settingsLoaded || !voice.dictation" @update:model-value="(v: unknown) => onVoiceChange('language', typeof v === 'string' ? v : '')" />
        </div>
      </div>
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('defaultSettings.voice.readAloud.label') }}</label>
          <p class="desc">{{ t('defaultSettings.voice.readAloud.description') }}</p>
          <p v-if="settingsLoaded && voice.read_aloud && effective.tts_model_id.source === 'none'" class="desc hint warn">
            {{ t('defaultSettings.voice.readAloud.noModel') }}
          </p>
        </div>
        <div class="setting-control">
          <Switch :model-value="voice.read_aloud" :disabled="!canEdit || saving || !settingsLoaded" @update:model-value="(v: boolean) => onVoiceChange('read_aloud', v)" />
        </div>
      </div>
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('defaultSettings.voice.autoRead.label') }}</label>
          <p class="desc">{{ t('defaultSettings.voice.autoRead.description') }}</p>
        </div>
        <div class="setting-control">
          <Switch :model-value="voice.auto_read" :disabled="!canEdit || saving || !settingsLoaded || !voice.read_aloud" @update:model-value="(v: boolean) => onVoiceChange('auto_read', v)" />
        </div>
      </div>
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('defaultSettings.voice.voiceName.label') }}</label>
          <p class="desc">{{ t('defaultSettings.voice.voiceName.description') }}</p>
        </div>
        <div class="setting-control model-control voice-control">
          <Input v-model="voiceNameDraft" :maxlength="100" :disabled="!canEdit || saving || !settingsLoaded || !voice.read_aloud" :placeholder="t('defaultSettings.voice.voiceName.placeholder')" @blur="onVoiceChange('voice_name', voiceNameDraft.trim())" @keydown.enter="onVoiceChange('voice_name', voiceNameDraft.trim())" />
          <!-- Aperçu : écouter la voix saisie avant de l'enregistrer (mousedown.prevent : le champ ne perd pas le focus,
               donc rien n'est enregistré en cliquant). -->
          <div class="voice-preview">
            <Button type="button" variant="outline" size="sm" :disabled="!canEdit || !settingsLoaded || previewing"
              @mousedown.prevent @click="playVoicePreview">
              <AppIcon name="sound" :size="14" aria-hidden="true" />
              {{ previewing ? t('defaultSettings.voice.voiceName.previewLoading') : t('defaultSettings.voice.voiceName.preview') }}
            </Button>
            <audio v-if="previewUrl" :src="previewUrl" controls autoplay class="voice-preview-audio" />
            <p v-if="previewError" class="voice-preview-error" role="alert">{{ previewError }}</p>
          </div>
        </div>
      </div>
    </div>

    <template v-if="webSearchSupported">
      <h3 class="group-title">{{ t('defaultSettings.webSearchGroup') }}</h3>
      <div class="settings-group">
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('defaultSettings.webSearch.label') }}</label>
            <p class="desc">{{ t('defaultSettings.webSearch.description') }}</p>
            <p v-if="!webSearchDefaultId" class="desc hint warn">{{ t('defaultSettings.webSearch.unset') }}</p>
          </div>
          <div class="setting-control model-control">
            <GsSelect :model-value="webSearchDefaultId" :options="webSearchOptions" :disabled="!canEdit || saving || webSearchLoading" :placeholder="t('defaultSettings.webSearch.placeholder')" clearable @update:model-value="onWebSearchChange" />
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { previewVoice } from '@/api/voice'
import { useI18n } from 'vue-i18n'
import ModelSelector from '@/components/ModelSelector.vue'
import type { ModelConfig } from '@/api/model'
import {
  getTenantDefaultSettings,
  updateTenantDefaultSettings,
  type DefaultSettings,
  type VoiceSettings,
} from '@/api/default-settings'
import { patchWebSearchProvider } from '@/api/web-search-provider'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import { useChatResourcesStore } from '@/stores/chatResources'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import {
  effectiveModelDefault,
  effectiveUtilityDefault,
  type DefaultModelType,
  type EffectiveDefault,
} from './defaultSettingsState'

type ModelField = Exclude<keyof DefaultSettings, 'voice'>

interface ModelSlot {
  field: ModelField
  key: string
  type: DefaultModelType
}

const modelSlots: ModelSlot[] = [
  { field: 'chat_model_id', key: 'chat', type: 'KnowledgeQA' },
  { field: 'utility_model_id', key: 'utility', type: 'KnowledgeQA' },
  { field: 'embedding_model_id', key: 'embedding', type: 'Embedding' },
  { field: 'rerank_model_id', key: 'rerank', type: 'Rerank' },
  { field: 'vlm_model_id', key: 'vlm', type: 'VLLM' },
  { field: 'asr_model_id', key: 'asr', type: 'ASR' },
  { field: 'tts_model_id', key: 'tts', type: 'TTS' },
]

const { t } = useI18n()
const authStore = useAuthStore()
const uiStore = useUIStore()
const chatResources = useChatResourcesStore()
const deploymentCapabilities = useDeploymentCapabilitiesStore()

const canEdit = computed(() => authStore.hasRole('admin'))
const saving = ref(false)
const settingsLoaded = ref(false)
const settingsLoadFailed = ref(false)

const settings = reactive<Record<ModelField, string>>({
  chat_model_id: '',
  utility_model_id: '',
  embedding_model_id: '',
  rerank_model_id: '',
  vlm_model_id: '',
  asr_model_id: '',
  tts_model_id: '',
})

const voice = reactive<VoiceSettings>({
  dictation: false,
  read_aloud: false,
  auto_read: false,
  voice_name: '',
  language: '',
})
const voiceNameDraft = ref('')
const previewing = ref(false)
const previewUrl = ref('')
const previewError = ref('')

// Écoute la voix saisie (pas encore enregistrée) avec le modèle de synthèse vocale de l'espace.
async function playVoicePreview() {
  previewing.value = true
  previewError.value = ''
  try {
    const audio = await previewVoice(voiceNameDraft.value.trim())
    if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = URL.createObjectURL(audio)
  } catch (err) {
    const detail = err instanceof Error ? err.message : ''
    previewError.value = t('defaultSettings.voice.voiceName.previewError') + (detail ? ` (${detail})` : '')
  } finally {
    previewing.value = false
  }
}
onBeforeUnmount(() => {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
})

const models = computed<ModelConfig[]>(() => chatResources.allModels.filter((m) => m.status === 'active'))

const effective = computed(() => {
  const out = {} as Record<ModelField, EffectiveDefault<ModelConfig>>
  for (const slot of modelSlots) {
    out[slot.field] = slot.field === 'utility_model_id'
      ? effectiveUtilityDefault(models.value, settings.utility_model_id, settings.chat_model_id)
      : effectiveModelDefault(models.value, slot.type, settings[slot.field])
  }
  return out
})

const modelName = (model: ModelConfig | null) => model?.display_name?.trim() || model?.name || ''

const effectiveHint = (slot: ModelSlot, state: EffectiveDefault<ModelConfig>) => {
  const name = modelName(state.model)
  if (state.stale) {
    return state.model
      ? t('defaultSettings.hints.staleFallback', { name })
      : t('defaultSettings.hints.staleNone')
  }
  switch (state.source) {
    case 'workspace':
      return t('defaultSettings.hints.workspace')
    case 'system':
      return t('defaultSettings.hints.system', { name })
    case 'auto':
      return t('defaultSettings.hints.auto', { name })
    case 'chat':
      return t('defaultSettings.hints.followChat', { name })
    default:
      return t(`defaultSettings.slots.${slot.key}.none`)
  }
}

const slotPlaceholder = (slot: ModelSlot) =>
  slot.field === 'utility_model_id'
    ? t('defaultSettings.followChatPlaceholder')
    : t('defaultSettings.unsetPlaceholder')

const loadSettings = async () => {
  settingsLoaded.value = false
  settingsLoadFailed.value = false
  try {
    const response = await getTenantDefaultSettings()
    if (!response.data) throw new Error('Default settings response is missing data')
    for (const slot of modelSlots) {
      settings[slot.field] = response.data[slot.field] || ''
    }
    Object.assign(voice, {
      dictation: false, read_aloud: false, auto_read: false, voice_name: '', language: '',
      ...(response.data.voice || {}),
    })
    voiceNameDraft.value = voice.voice_name
    settingsLoaded.value = true
  } catch (error) {
    settingsLoadFailed.value = true
    console.error('Failed to load default settings:', error)
  }
}

const onModelChange = async (field: ModelField, id: string) => {
  if (!canEdit.value || !settingsLoaded.value || saving.value || settings[field] === (id || '')) return
  const previous = settings[field]
  settings[field] = id || ''
  saving.value = true
  try {
    await updateTenantDefaultSettings(payload())
    // Refresh every picker. A failed refresh must not undo an already saved choice.
    await chatResources.ensureModels(true).catch((error) => {
      console.error('Failed to refresh models after saving defaults:', error)
    })
    toast.success(t('defaultSettings.toasts.saveSuccess'))
  } catch (error: any) {
    settings[field] = previous
    toast.error(t('defaultSettings.toasts.saveFailed', { message: error?.message || '' }))
  } finally {
    saving.value = false
  }
}

const payload = (): DefaultSettings => ({ ...settings, voice: { ...voice } })

// Voice changes save on their own; a failed save restores the previous value.
const onVoiceChange = async <K extends keyof VoiceSettings>(key: K, value: VoiceSettings[K]) => {
  if (!canEdit.value || !settingsLoaded.value || saving.value || voice[key] === value) return
  const previous = { ...voice }
  voice[key] = value
  if (key === 'read_aloud' && !value) voice.auto_read = false
  saving.value = true
  try {
    // The endpoint replaces every default: start from what is stored now,
    // so another administrator's model choice made meanwhile is kept.
    const latest = await getTenantDefaultSettings()
    if (latest.data) {
      for (const slot of modelSlots) settings[slot.field] = latest.data[slot.field] || ''
    }
    await updateTenantDefaultSettings(payload())
    toast.success(t('defaultSettings.toasts.saveSuccess'))
  } catch (error: any) {
    Object.assign(voice, previous)
    voiceNameDraft.value = voice.voice_name
    toast.error(t('defaultSettings.toasts.saveFailed', { message: error?.message || '' }))
  } finally {
    saving.value = false
  }
}

const voiceLanguageOptions = computed(() => [
  { label: t('defaultSettings.voice.languageAuto'), value: '' },
  { label: 'Français', value: 'fr' },
  { label: 'English', value: 'en' },
  { label: 'Español', value: 'es' },
  { label: 'Deutsch', value: 'de' },
  { label: 'Italiano', value: 'it' },
  { label: 'Português', value: 'pt' },
  { label: 'العربية', value: 'ar' },
])

const webSearchSupported = computed(() => deploymentCapabilities.isSupported('settings.websearch'))
const webSearchProviders = computed(() => chatResources.webSearchProviders)
const webSearchLoading = ref(false)

const webSearchDefaultId = computed(() => webSearchProviders.value.find((p) => p.is_default)?.id || '')
const webSearchOptions = computed(() =>
  webSearchProviders.value
    .filter((p) => p.id)
    .map((p) => ({ label: p.name, value: p.id as string })),
)

const loadWebSearchProviders = async () => {
  webSearchLoading.value = true
  try {
    await chatResources.ensureWebSearchProviders(true)
  } catch (error) {
    console.error('Failed to load web search providers:', error)
  } finally {
    webSearchLoading.value = false
  }
}

// Providers keep their own is_default flag; setting one clears the others
// on the server, so clearing is the only case that targets the old default.
const onWebSearchChange = async (value: unknown) => {
  const id = typeof value === 'string' ? value : ''
  const current = webSearchDefaultId.value
  if (!canEdit.value || saving.value || webSearchLoading.value || id === current) return
  saving.value = true
  try {
    if (id) {
      await patchWebSearchProvider(id, { is_default: true })
    } else if (current) {
      await patchWebSearchProvider(current, { is_default: false })
    }
    for (const provider of webSearchProviders.value) {
      provider.is_default = provider.id === id
    }
    await loadWebSearchProviders()
    toast.success(t('defaultSettings.toasts.saveSuccess'))
  } catch (error: any) {
    toast.error(t('defaultSettings.toasts.saveFailed', { message: error?.message || '' }))
  } finally {
    saving.value = false
  }
}

const openModels = (type: DefaultModelType) => {
  const subsection = type === 'KnowledgeQA' ? 'chat' : type === 'VLLM' ? 'vllm' : type.toLowerCase()
  uiStore.openSettings('models', subsection)
  window.dispatchEvent(
    new CustomEvent('settings-nav', { detail: { section: 'models', subsection } }),
  )
}

onMounted(() => {
  void chatResources.ensureModels(true).catch(() => {})
  void loadSettings()
  if (webSearchSupported.value) void loadWebSearchProviders()
})
</script>

<style lang="less" scoped>
.voice-control {
  flex-direction: column;
  align-items: stretch;
}
.voice-preview {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  margin-top: 8px;
}
.voice-preview-audio {
  width: 100%;
  max-width: 360px;
  height: 36px;
}
.voice-preview-error {
  margin: 0;
  font-size: 12px;
  color: var(--destructive);
}
@import (reference) '@/components/css/settings-section.less';

.default-settings {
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

  &.readonly {
    margin-top: 6px;
    color: var(--td-warning-color);
  }
}

.group-title {
  margin: 24px 0 0;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.group-desc {
  margin: 4px 0 0;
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

  .hint {
    margin-top: 4px !important;
    color: var(--td-text-color-placeholder);

    &.warn {
      color: var(--td-warning-color);
    }
  }
}

.setting-control {
  .setting-control();
}

.model-control {
  min-width: 280px;
}
</style>
