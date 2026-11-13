<template>
  <div class="graph-settings gs-ui" :class="{ 'graph-settings--embedded': embedded }">
    <div v-if="!embedded" class="section-header">
      <h2>{{ t('graphSettings.title') }}</h2>
      <p class="section-description">{{ t('graphSettings.description') }}</p>
    </div>
    <div
      v-if="graphAvailability !== 'enabled'"
      class="graph-disabled"
      :class="{ 'graph-disabled--loading': graphAvailability === 'loading' }"
      :role="graphAvailability === 'loading' ? 'status' : 'alert'"
    >
      <span class="graph-disabled-icon">
        <AppIcon :name="graphAvailability === 'loading' ? 'info-circle' : 'chart-bubble'" />
      </span>
      <div class="graph-disabled-text">
        <p>{{ graphAvailabilityMessage }}</p>
      </div>
      <Button
        v-if="graphAvailability === 'error'"
        size="sm"
        variant="outline"
        @click="loadSystemInfo(true)"
      >
        {{ t('common.retry') }}
      </Button>
      <Button
        v-if="graphAvailability === 'disabled' && !embedded"
        size="sm"
        variant="outline"
        @click="handleOpenGraphGuide"
      >
        <AppIcon name="help-circle" />
        {{ t('graphSettings.howToEnable') }}
      </Button>
    </div>

    <div v-if="isGraphDatabaseEnabled" class="settings-group">
      <!-- 启用实体关系提取 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('graphSettings.enableLabel') }}</label>
          <p class="desc">{{ t('graphSettings.enableDescription') }}</p>
        </div>
        <div class="setting-control">
          <Switch
            v-model="localGraphExtract.enabled"
            :aria-label="t('graphSettings.enableLabel')"
            @update:model-value="handleEnabledChange"
          />
        </div>
      </div>

      <div v-if="localGraphExtract.enabled" class="setting-row vertical">
        <div class="setting-info">
          <label>{{ t('graphSettings.customInstructionsLabel') }}</label>
          <p class="desc">{{ t('graphSettings.customInstructionsDescription') }}</p>
        </div>
        <div class="setting-control full-width">
          <Textarea
            v-model="localGraphExtract.customInstructions"
            :placeholder="t('graphSettings.customInstructionsPlaceholder')"
            :maxlength="4000"
            :rows="3"
            class="max-h-48"
            @update:model-value="handleConfigChange"
          />
        </div>
      </div>

      <!-- 关系类型配置 -->
      <div v-if="localGraphExtract.enabled" class="setting-row vertical">
        <div class="setting-info">
          <label>{{ t('graphSettings.tagsLabel') }}</label>
          <p class="desc">{{ t('graphSettings.tagsDescription') }}</p>
        </div>
        <div class="setting-control full-width">
          <div class="tags-control-group">
<Button
              v-if="canRunGraphExtract"
              variant="outline"
              :disabled="!modelStatus.llm.available || tagFabring"
              @click="handleFabriTag"
              class="gen-tags-btn"
            >
              <Spinner v-if="tagFabring" />
              {{ t('graphSettings.generateRandomTags') }}
            </Button>
<MultiSelectField
              v-model="localGraphExtract.tags"
              :options="localGraphExtract.tags.map((tag) => ({ label: tag, value: tag }))"
              creatable
              :placeholder="t('graphSettings.tagsPlaceholder')"
              :aria-label="t('graphSettings.tagsLabel')"
              class="graph-tags-select"
              @change="handleTagsChange"
            />
          </div>
          <div v-if="!modelStatus.llm.available" class="control-tip">
            <AppIcon name="info-circle" class="tip-icon" />
            <span>{{ t('graphSettings.completeModelConfig') }}</span>
          </div>
        </div>
      </div>

      <!-- 示例文本 -->
      <div v-if="localGraphExtract.enabled" class="setting-row vertical">
        <div class="setting-info">
          <label>{{ t('graphSettings.sampleTextLabel') }}</label>
          <p class="desc">{{ t('graphSettings.sampleTextDescription') }}</p>
        </div>
        <div class="setting-control full-width">
          <div class="text-control-group">
<Button
              v-if="canRunGraphExtract"
              variant="outline"
              :disabled="!modelStatus.llm.available || textFabring"
              @click="handleFabriText"
              class="gen-text-btn"
            >
              <Spinner v-if="textFabring" />
              {{ t('graphSettings.generateRandomText') }}
            </Button>
<div class="w-full">
              <Textarea
                v-model="localGraphExtract.text"
                :placeholder="t('graphSettings.sampleTextPlaceholder')"
                :rows="6"
                maxlength="5000"
                class="max-h-72 w-full"
                @update:model-value="handleTextChange"
              />
              <div class="mt-1 text-right text-xs text-muted-foreground">{{ (localGraphExtract.text || '').length }}/5000</div>
            </div>
          </div>
          <div v-if="!modelStatus.llm.available" class="control-tip">
            <AppIcon name="info-circle" class="tip-icon" />
            <span>{{ t('graphSettings.completeModelConfig') }}</span>
          </div>
        </div>
      </div>

      <!-- 实体列表 -->
      <div v-if="localGraphExtract.enabled && localGraphExtract.nodes.length > 0" class="setting-row vertical">
        <div class="setting-info">
          <label>{{ t('graphSettings.entityListLabel') }}</label>
          <p class="desc">{{ t('graphSettings.entityListDescription') }}</p>
        </div>
        <div class="setting-control full-width">
          <div class="node-list">
            <div v-for="(node, nodeIndex) in localGraphExtract.nodes" :key="nodeIndex" class="node-item">
              <div class="node-header">
                <AppIcon name="user" class="node-icon" />
                <Input
                  v-model="node.name"
                  :placeholder="t('graphSettings.nodeNamePlaceholder')"
                  @update:model-value="handleNodesChange"
                  class="node-name-input"
                />
                <Button variant="outline" size="icon-sm" :aria-label="t('common.delete')" @click="removeNode(nodeIndex)">
                  <AppIcon name="delete" />
                </Button>
              </div>
              <div class="node-attributes">
                <div v-for="(attribute, attrIndex) in node.attributes" :key="attrIndex" class="attribute-item">
                  <Input
                    v-model="node.attributes[attrIndex]"
                    :placeholder="t('graphSettings.attributePlaceholder')"
                    @update:model-value="handleNodesChange"
                    class="attribute-input"
                  />
                  <Button variant="outline" size="icon-sm" :aria-label="t('common.delete')"
                    @click="removeAttribute(nodeIndex, attrIndex)">
                    <AppIcon name="close" />
                  </Button>
                </div>
                <Button variant="outline" size="sm" @click="addAttribute(nodeIndex)" class="add-attr-btn">
                  {{ t('graphSettings.addAttribute') }}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 添加实体按钮 -->
      <div v-if="localGraphExtract.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('graphSettings.manageEntitiesLabel') }}</label>
          <p class="desc">{{ t('graphSettings.manageEntitiesDescription') }}</p>
        </div>
        <div class="setting-control">
          <Button @click="addNode">
            {{ t('graphSettings.addEntity') }}
          </Button>
        </div>
      </div>

      <!-- 关系列表 -->
      <div v-if="localGraphExtract.enabled && localGraphExtract.relations.length > 0" class="setting-row vertical">
        <div class="setting-info">
          <label>{{ t('graphSettings.relationListLabel') }}</label>
          <p class="desc">{{ t('graphSettings.relationListDescription') }}</p>
        </div>
        <div class="setting-control full-width">
          <div class="relation-list">
            <div v-for="(relation, index) in localGraphExtract.relations" :key="index" class="relation-item">
<Select v-model="relation.node1" @update:model-value="handleRelationsChange">
                <SelectTrigger class="relation-select" :aria-label="t('graphSettings.selectEntity')">
                  <SelectValue :placeholder="t('graphSettings.selectEntity')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="node in localGraphExtract.nodes.filter((n) => n.name)" :key="node.name" :value="node.name">
                    {{ node.name }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <AppIcon name="arrow-right" class="relation-arrow" />
<Input
                v-model="relation.type"
                :list="`graph-relation-tags-${index}`"
                :placeholder="t('graphSettings.selectRelationType')"
                :aria-label="t('graphSettings.selectRelationType')"
                class="relation-select"
                @update:model-value="handleRelationsChange"
              />
              <datalist :id="`graph-relation-tags-${index}`">
                <option v-for="tag in localGraphExtract.tags" :key="tag" :value="tag" />
              </datalist>
              <AppIcon name="arrow-right" class="relation-arrow" />
<Select v-model="relation.node2" @update:model-value="handleRelationsChange">
                <SelectTrigger class="relation-select" :aria-label="t('graphSettings.selectEntity')">
                  <SelectValue :placeholder="t('graphSettings.selectEntity')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="node in localGraphExtract.nodes.filter((n) => n.name)" :key="node.name" :value="node.name">
                    {{ node.name }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline" size="icon-sm" :aria-label="t('common.delete')" @click="removeRelation(index)">
                <AppIcon name="delete" />
              </Button>
            </div>
          </div>
        </div>
      </div>

      <!-- 添加关系按钮 -->
      <div v-if="localGraphExtract.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('graphSettings.manageRelationsLabel') }}</label>
          <p class="desc">{{ t('graphSettings.manageRelationsDescription') }}</p>
        </div>
        <div class="setting-control">
          <Button @click="addRelation">
            {{ t('graphSettings.addRelation') }}
          </Button>
        </div>
      </div>

      <!-- 提取操作按钮 -->
      <div v-if="localGraphExtract.enabled" class="setting-row">
        <div class="setting-info">
          <label>{{ t('graphSettings.extractActionsLabel') }}</label>
          <p class="desc">{{ t('graphSettings.extractActionsDescription') }}</p>
        </div>
        <div class="setting-control">
          <div class="action-buttons">
            <Button
              v-if="canRunGraphExtract"
              :disabled="!modelStatus.llm.available || !localGraphExtract.text || extracting"
              @click="handleExtract"
            >
              <Spinner v-if="extracting" />
              {{ extracting ? t('graphSettings.extracting') : t('graphSettings.startExtraction') }}
            </Button>
            <Button variant="outline" @click="defaultExtractExample">
              {{ t('graphSettings.defaultExample') }}
            </Button>
            <Button variant="outline" @click="clearExtractExample">
              {{ t('graphSettings.clearExample') }}
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import MultiSelectField from './MultiSelectField.vue'
import { useI18n } from 'vue-i18n'
import { extractTextRelations, fabriText, fabriTag, type Node, type Relation } from '@/api/initialization'
import { useEditorResourcesStore } from '@/stores/editorResources'
import { useAuthStore } from '@/stores/auth'
import { docsUrl } from '@/utils/docsUrl'

const { t } = useI18n()
const authStore = useAuthStore()

// canRunGraphExtract 对应后端 POST /initialization/extract/{fabri-tag,fabri-text,
// text-relation} 的 g.Admin() 守卫——这三个都是会调用大模型 + 写库的 admin
// 工具。Contributor 看到按钮点了只会撞 403。
const canRunGraphExtract = computed(() => authStore.hasRole('admin'))

interface GraphExtractConfig {
  enabled: boolean
  text: string
  tags: string[]
  nodes: Node[]
  relations: Relation[]
  customInstructions?: string
}

interface Props {
  graphExtract: GraphExtractConfig
  modelId: string
  allModels?: any[]
  embedded?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  embedded: false,
})

const emit = defineEmits<{
  'update:graphExtract': [value: GraphExtractConfig]
}>()

const modelStatus = computed(() => ({
  llm: {
    available: !!props.modelId
  }
}))

// 本地状态
const localGraphExtract = ref<GraphExtractConfig>({
  ...props.graphExtract,
  nodes: props.graphExtract.nodes || [],
  relations: props.graphExtract.relations || [],
  customInstructions: props.graphExtract.customInstructions || ''
})

// 加载状态
const tagFabring = ref(false)
const textFabring = ref(false)
const extracting = ref(false)

const graphAvailability = ref<'loading' | 'enabled' | 'disabled' | 'error'>('loading')
const isGraphDatabaseEnabled = computed(() => graphAvailability.value === 'enabled')
const graphAvailabilityMessage = computed(() => {
  if (graphAvailability.value === 'loading') return t('graphSettings.checkingAvailability')
  if (graphAvailability.value === 'error') return t('graphSettings.checkAvailabilityFailed')
  return t('graphSettings.disabledWarning')
})

// Watch for prop changes
watch(() => props.graphExtract, (newVal) => {
  localGraphExtract.value = {
    ...newVal,
    nodes: newVal.nodes || [],
    relations: newVal.relations || [],
    customInstructions: newVal.customInstructions || ''
  }
}, { deep: true })

// 处理配置变更
const handleConfigChange = () => {
  emit('update:graphExtract', localGraphExtract.value)
}

// 处理启用/禁用切换
const handleEnabledChange = () => {
  // 当关闭提取功能时，清空示例数据，但保留自定义指令以便再次启用时恢复。
  if (!localGraphExtract.value.enabled) {
    localGraphExtract.value.text = ''
    localGraphExtract.value.tags = []
    localGraphExtract.value.nodes = []
    localGraphExtract.value.relations = []
  }
  handleConfigChange()
}

const handleTagsChange = () => {
  handleConfigChange()
}

const handleTextChange = () => {
  handleConfigChange()
}

const handleNodesChange = () => {
  handleConfigChange()
}

const handleRelationsChange = () => {
  handleConfigChange()
}

// 节点操作
const addNode = () => {
  if (!localGraphExtract.value.nodes) {
    localGraphExtract.value.nodes = []
  }
  localGraphExtract.value.nodes.push({
    name: '',
    attributes: []
  })
  handleNodesChange()
}

const removeNode = (index: number) => {
  localGraphExtract.value.nodes.splice(index, 1)
  handleNodesChange()
}

const addAttribute = (nodeIndex: number) => {
  localGraphExtract.value.nodes[nodeIndex].attributes.push('')
  handleNodesChange()
}

const removeAttribute = (nodeIndex: number, attrIndex: number) => {
  localGraphExtract.value.nodes[nodeIndex].attributes.splice(attrIndex, 1)
  handleNodesChange()
}

// 关系操作
const addRelation = () => {
  if (!localGraphExtract.value.relations) {
    localGraphExtract.value.relations = []
  }
  localGraphExtract.value.relations.push({
    node1: '',
    node2: '',
    type: ''
  })
  handleRelationsChange()
}

const removeRelation = (index: number) => {
  localGraphExtract.value.relations.splice(index, 1)
  handleRelationsChange()
}

// 生成随机标签
const handleFabriTag = async () => {
  tagFabring.value = true
  try {
    const response = await fabriTag({})
    localGraphExtract.value.tags = response.tags || []
    handleTagsChange()
    toast.success(t('graphSettings.tagsGenerated'))
  } catch (error: any) {
    console.error('Failed to generate tags:', error)
    toast.error(t('graphSettings.tagsGenerateFailed'))
  } finally {
    tagFabring.value = false
  }
}

// 生成随机文本
const handleFabriText = async () => {
  if (!props.modelId) {
    toast.warning(t('graphSettings.completeModelConfig'))
    return
  }
  
  textFabring.value = true
  try {
    const response = await fabriText({
      tags: localGraphExtract.value.tags,
      model_id: props.modelId
    })
    localGraphExtract.value.text = response.text || ''
    handleTextChange()
    toast.success(t('graphSettings.textGenerated'))
  } catch (error: any) {
    console.error('Failed to generate text:', error)
    toast.error(t('graphSettings.textGenerateFailed'))
  } finally {
    textFabring.value = false
  }
}

// 提取实体关系
const handleExtract = async () => {
  if (!props.modelId) {
    toast.warning(t('graphSettings.completeModelConfig'))
    return
  }
  
  if (!localGraphExtract.value.text) {
    toast.warning(t('graphSettings.pleaseInputText'))
    return
  }
  
  extracting.value = true
  try {
    const response = await extractTextRelations({
      text: localGraphExtract.value.text,
      tags: localGraphExtract.value.tags,
      model_id: props.modelId
    })
    localGraphExtract.value.nodes = response.nodes || []
    localGraphExtract.value.relations = response.relations || []
    handleNodesChange()
    toast.success(t('graphSettings.extractSuccess'))
  } catch (error: any) {
    console.error('Failed to extract relations:', error)
    toast.error(t('graphSettings.extractFailed'))
  } finally {
    extracting.value = false
  }
}

// 默认示例
const defaultExtractExample = () => {
  localGraphExtract.value.text = `"Romeo and Juliet" is a tragedy written by William Shakespeare early in his career, and is one of the most frequently performed plays in world literature. The play follows two young lovers from feuding families in Verona, Italy — the Montagues and the Capulets. Written around 1594-1596, it was first published in quarto in 1597. The full title is "The Most Excellent and Lamentable Tragedy of Romeo and Juliet." The story has been adapted countless times for stage, film, and other media.`
  localGraphExtract.value.tags = ['Author', 'Alias']
  localGraphExtract.value.nodes = [
    {name: 'Romeo and Juliet', attributes: ['One of the most frequently performed plays', 'Written around 1594-1596', 'A tragedy']},
    {name: 'The Most Excellent and Lamentable Tragedy of Romeo and Juliet', attributes: ['Full title of Romeo and Juliet']},
    {name: 'William Shakespeare', attributes: ['English playwright', 'Author of Romeo and Juliet']},
    {name: 'Verona', attributes: ['City in Italy', 'Setting of the play']}
  ]
  localGraphExtract.value.relations = [
    {node1: 'Romeo and Juliet', node2: 'The Most Excellent and Lamentable Tragedy of Romeo and Juliet', type: 'Alias'},
    {node1: 'Romeo and Juliet', node2: 'William Shakespeare', type: 'Author'},
    {node1: 'Romeo and Juliet', node2: 'Verona', type: 'Setting'}
  ]
  handleNodesChange()
  toast.success(t('graphSettings.exampleLoaded'))
}

// 清除示例
const clearExtractExample = () => {
  localGraphExtract.value.text = ''
  localGraphExtract.value.tags = []
  localGraphExtract.value.nodes = []
  localGraphExtract.value.relations = []
  handleNodesChange()
  toast.success(t('graphSettings.exampleCleared'))
}

const editorResources = useEditorResourcesStore()

let systemInfoRequest = 0
const loadSystemInfo = async (force = false) => {
  const request = ++systemInfoRequest
  graphAvailability.value = 'loading'
  try {
    await editorResources.ensureSystemInfo(force)
    if (request !== systemInfoRequest) return
    const engine = editorResources.systemInfo?.graph_database_engine
    const name = typeof engine === 'string' ? engine.trim() : ''
    graphAvailability.value = !name ? 'error' : name === 'Not Enabled' ? 'disabled' : 'enabled'
  } catch (error: any) {
    if (request !== systemInfoRequest) return
    graphAvailability.value = 'error'
    console.error('Failed to load system info:', error)
  }
}

const graphGuideUrl =
  import.meta.env.VITE_KG_GUIDE_URL || docsUrl('knowledgeGraph')

// Open guide documentation to show how to enable graph database
const handleOpenGraphGuide = () => {
  window.open(graphGuideUrl, '_blank', 'noopener')
}

// 初始化
onMounted(async () => {
  await loadSystemInfo()
})
</script>

<style lang="less" scoped>
.graph-settings {
  width: 100%;
}

.section-header {
  margin-bottom: 20px;

  h2 {
    font-size: var(--app-text-3xl);
    font-weight: 600;
    color: var(--td-text-color-primary);
    margin: 0 0 6px 0;
  }

  .section-description {
    font-size: var(--app-text-base);
    color: var(--td-text-color-secondary);
    margin: 0;
    line-height: 1.5;
  }
}

.graph-disabled {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border: 1px dashed var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
}

.graph-disabled-icon {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: var(--app-radius-md);
  font-size: var(--app-text-2xl);
  color: var(--td-warning-color);
  background: var(--td-warning-color-light);
}

.graph-disabled-text {
  flex: 1;
  min-width: 0;

  p {
    margin: 0;
    font-size: var(--app-text-md);
    line-height: 1.5;
    color: var(--td-text-color-secondary);
  }
}

.graph-disabled--loading .graph-disabled-icon {
  color: var(--td-brand-color);
  background: var(--td-brand-color-light);
}

.settings-group {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.setting-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 16px 0;
  border-bottom: 1px solid var(--td-component-stroke);

  &:last-child {
    border-bottom: none;
  }

  &.vertical {
    flex-direction: column;
    gap: 12px;

    .setting-control {
      width: 100%;
      max-width: 100%;
    }
  }
}

.setting-info {
  flex: 0 0 40%;
  max-width: 40%;
  padding-right: 24px;

  label {
    font-size: var(--app-text-lg);
    font-weight: 500;
    color: var(--td-text-color-primary);
    display: block;
    margin-bottom: 4px;
  }

  .desc {
    font-size: var(--app-text-md);
    color: var(--td-text-color-secondary);
    margin: 0;
    line-height: 1.5;
  }
}

.setting-control {
  flex: 0 0 55%;
  max-width: 55%;
  display: flex;
  justify-content: flex-end;
  align-items: center;

  &.full-width {
    width: 100%;
    max-width: 100%;
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
}

.tags-control-group,
.text-control-group {
  display: flex;
  gap: 12px;
  width: 100%;
  align-items: flex-start;
}

.graph-tags-select {
  flex: 1;
  min-width: 0;
  width: 100%;
}

@media (max-width: 768px) {
  .setting-row:not(.vertical) {
    flex-direction: column;
    gap: 12px;
  }

  .setting-info,
  .setting-control {
    flex: 1 1 auto;
    max-width: 100%;
    padding-right: 0;
  }

  .setting-control {
    justify-content: flex-start;
  }

  .tags-control-group {
    flex-direction: column;
    align-items: stretch;
  }

  .relation-item {
    flex-direction: column;
    align-items: stretch;

    .relation-arrow {
      align-self: center;
      transform: rotate(90deg);
    }
  }
}

.text-control-group {
  flex-direction: column;
}

.control-tip {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--app-text-md);
  color: var(--td-text-color-secondary);

  .tip-icon {
    color: var(--td-brand-color);
  }
}

.node-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
}

.node-item {
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  padding: 16px;
}

.node-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;

  .node-icon {
    font-size: var(--app-text-3xl);
    color: var(--td-brand-color);
  }

  .node-name-input {
    flex: 1;
  }
}

.node-attributes {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-left: 32px;
}

.attribute-item {
  display: flex;
  gap: 8px;
  align-items: center;

  .attribute-input {
    flex: 1;
  }
}

.add-attr-btn {
  align-self: flex-start;
}

.relation-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.relation-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);

  .relation-select {
    flex: 1;
    min-width: 150px;
  }

  .relation-arrow {
    color: var(--td-text-color-secondary);
    font-size: var(--app-text-xl);
  }
}

@media (max-width: 768px) {
  .relation-item .relation-select {
    min-width: 0;
    width: 100%;
  }
}

.action-buttons {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.graph-settings--embedded {
  .graph-disabled {
    margin-bottom: 12px;
  }

  .setting-row:not(.vertical) {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
    padding: 12px 0;
  }

  .setting-row:not(.vertical) .setting-info {
    flex: none;
    max-width: none;
    padding-right: 0;
  }

  .setting-row:not(.vertical) .setting-control {
    align-self: flex-start;
  }
}
</style>
