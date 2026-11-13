<template>
  <div class="gs-ui model-selector flex w-full min-w-0 items-center gap-1">
    <Combobox :model-value="selectedModelId || ''" :disabled="disabled" :ignore-filter="true"
      @update:model-value="(v) => handleModelChange(v ? String(v) : '')"
      @update:open="(open) => { if (!open) query = '' }">
      <ComboboxAnchor as-child>
        <ComboboxTrigger as-child>
          <Button variant="outline" role="combobox" :disabled="disabled" :aria-label="placeholderText"
            :aria-invalid="status === 'error' || undefined"
            class="min-w-0 flex-1 justify-between font-normal">
            <span v-if="selectedModel && showContextWindow" class="selected-model">
              <span class="selected-model__name">{{ modelDisplayName(selectedModel) }}</span>
              <span
                class="model-ctx"
                :class="{ 'model-ctx--default': isDefaultContextWindow(selectedModel.parameters?.context_window) }"
                :title="contextWindowTitle(selectedModel.parameters?.context_window)"
              >{{ formatContextWindow(selectedModel.parameters?.context_window) }}</span>
            </span>
            <span v-else class="truncate" :class="{ 'text-muted-foreground': !selectedModel }">
              {{ selectedModel ? modelDisplayName(selectedModel) : (selectedModelId || placeholderText) }}
            </span>
            <Spinner v-if="loading" class="ml-2" />
            <ChevronsUpDownIcon v-else class="ml-2 size-4 shrink-0 opacity-50" />
          </Button>
        </ComboboxTrigger>
      </ComboboxAnchor>
      <ComboboxList class="w-(--reka-combobox-trigger-width) min-w-[260px]">
        <ComboboxInput v-model="query" :placeholder="t('pilotage.search')" />
        <ComboboxEmpty v-if="!filteredModels.length" class="py-4 text-center text-sm text-muted-foreground">
          {{ t('pilotage.noMatch') }}
        </ComboboxEmpty>
        <ComboboxGroup class="max-h-64 overflow-y-auto p-1">
          <!-- 已有的模型选项 -->
          <ComboboxItem v-for="model in filteredModels" :key="model.id" :value="model.id">
            <div class="model-option">
              <AppIcon name="check-circle-filled" class="model-icon" />
              <span class="model-name">{{ modelDisplayName(model) }}</span>
              <span v-if="model.display_name" class="model-raw-name">{{ model.name }}</span>
              <Badge variant="info" v-if="model.is_builtin">{{ $t('model.builtinTag') }}</Badge>
              <Badge variant="success" v-if="isDefaultModelForType(model, modelType)">{{ $t('model.defaultTag') }}</Badge>
              <span
                v-if="showContextWindow"
                class="model-ctx"
                :class="{ 'model-ctx--default': isDefaultContextWindow(model.parameters?.context_window) }"
                :title="contextWindowTitle(model.parameters?.context_window)"
              >{{ formatContextWindow(model.parameters?.context_window) }}</span>
            </div>
          </ComboboxItem>
          <!-- 添加模型选项（在底部） -->
          <ComboboxItem v-if="!disabled" value="__add_model__" class="add-model-option">
            <div class="model-option add">
              <AppIcon name="add" class="add-icon" />
              <span class="model-name">{{ $t('model.addModelInSettings') }}</span>
            </div>
          </ComboboxItem>
        </ComboboxGroup>
      </ComboboxList>
    </Combobox>
    <Button v-if="clearable && selectedModelId && !disabled" type="button" variant="ghost" size="icon" class="shrink-0"
      :aria-label="t('common.clear')" @click="handleModelChange('')"><XIcon /></Button>
  </div>
</template>

<script setup lang="ts">
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Combobox, ComboboxAnchor, ComboboxEmpty, ComboboxGroup, ComboboxInput, ComboboxItem, ComboboxList, ComboboxTrigger } from '@/components/ui/combobox'
import { Spinner } from '@/components/ui/spinner'
import { ChevronsUpDownIcon, XIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref, computed, watch, onMounted } from 'vue'
import { type ModelConfig } from '@/api/model'
import { useChatResourcesStore } from '@/stores/chatResources'
import { useI18n } from 'vue-i18n'
import { filterModelsByType } from './modelSelectorFilter'
import { isDefaultModelForType } from '@/utils/modelDefaults'
import {
  formatContextWindow,
  isDefaultContextWindow,
  effectiveContextWindow,
  modelHasContextWindow,
} from '@/utils/contextWindow'

interface Props {
  modelType: 'KnowledgeQA' | 'Embedding' | 'Rerank' | 'VLLM' | 'ASR' | 'TTS'
  selectedModelId?: string
  disabled?: boolean
  placeholder?: string
  status?: 'default' | 'success' | 'warning' | 'error'
  clearable?: boolean
  // 可选：外部传入的所有模型列表，如果提供则不调用API
  allModels?: ModelConfig[]
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false,
  placeholder: '',
  status: 'default',
  clearable: false,
})

const emit = defineEmits<{
  'update:selectedModelId': [value: string]
  'add-model': []
}>()

const models = ref<ModelConfig[]>([])
const loading = ref(false)
const { t } = useI18n()
const chatResources = useChatResourcesStore()

const placeholderText = computed(() => {
  return props.placeholder || t('model.selectModelPlaceholder')
})

const modelDisplayName = (model: ModelConfig) => {
  const displayName = model.display_name?.trim()
  return displayName || model.name
}

const showContextWindow = computed(() => modelHasContextWindow(props.modelType))

const contextWindowTitle = (tokens?: number) => {
  if (isDefaultContextWindow(tokens)) {
    return t('model.editor.contextWindowDefaultHint', { value: formatContextWindow(tokens) })
  }
  return t('model.editor.contextWindowTokens', { count: effectiveContextWindow(tokens) })
}

// 外部传入 allModels 时跟着 prop 走；否则用空间级缓存，设置页改完窗口立刻能看见。
watch(
  () => [props.allModels, props.modelType, chatResources.allModels] as const,
  ([newModels]) => {
    const source = Array.isArray(newModels) ? newModels : chatResources.allModels
    models.value = filterModelsByType(source, props.modelType)
  },
  { immediate: true },
)

// Recherche dans la liste (nom affiché ou nom technique).
const query = ref('')
const filteredModels = computed(() => {
  const q = query.value.trim().toLowerCase()
  // Seuls les modèles enregistrés (avec un id) peuvent être choisis.
  const saved = models.value.filter((m): m is ModelConfig & { id: string } => !!m.id)
  if (!q) return saved
  return saved.filter(m => modelDisplayName(m).toLowerCase().includes(q) || m.name.toLowerCase().includes(q))
})

const selectedModel = computed(() => {
  if (!props.selectedModelId) return null
  return models.value.find(m => m.id === props.selectedModelId)
})

// 加载模型列表（仅在未提供 allModels 时调用）
const loadModels = async () => {
  if (props.allModels) {
    return
  }

  loading.value = true
  try {
    await chatResources.ensureModels()
    models.value = filterModelsByType(chatResources.allModels, props.modelType)
  } catch (error) {
    console.error(t('model.loadFailed'), error)
    toast.error(t('model.loadFailed'))
    models.value = []
  } finally {
    loading.value = false
  }
}

// 处理模型选择变化
const handleModelChange = (value?: string) => {
  // 如果选择的是添加模型选项，触发添加事件而不更新选中值
  if (value === '__add_model__') {
    emit('add-model')
    return
  }
  emit('update:selectedModelId', value || '')
}

// 暴露刷新方法给父组件
defineExpose({
  refresh: loadModels
})

onMounted(() => {
  // 只有在没有提供 allModels 时才加载
  if (!props.allModels) {
    loadModels()
  }
})
</script>

<style lang="less" scoped>
.model-selector {
  width: 100%;
}

.model-option {
  display: flex;
  align-items: center;
  gap: 8px;
  
  .model-icon {
    font-size: var(--app-text-base);
    color: var(--td-brand-color);
  }
  
  .add-icon {
    font-size: var(--app-text-base);
    color: var(--td-brand-color);
  }
  
  .model-name {
    flex: 0 1 auto;
    min-width: 0;
    font-size: var(--app-text-md);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .model-raw-name {
    flex: 1;
    min-width: 0;
    font-size: var(--app-text-sm);
    color: var(--td-text-color-placeholder);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .model-ctx {
    margin-left: auto;
  }
  
  &.add {
    .model-name {
      color: var(--td-brand-color);
      font-weight: 500;
    }
  }
}

.model-ctx {
  flex-shrink: 0;
  font-size: var(--app-text-xs);
  font-variant-numeric: tabular-nums;
  color: var(--td-text-color-secondary);
  background: var(--td-bg-color-secondarycontainer);
  padding: 0 6px;
  border-radius: var(--app-radius-xs);
  line-height: 18px;

  &--default {
    color: var(--td-text-color-placeholder);
  }
}

.selected-model {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  max-width: 100%;

  &__name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
