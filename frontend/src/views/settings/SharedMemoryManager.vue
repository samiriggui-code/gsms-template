<template>
  <div class="shared-memory-manager">
    <div class="manager-toolbar">
      <ToggleGroup type="single" variant="outline" size="sm" :model-value="scope" @update:model-value="(v) => { if (v) { scope = v as typeof scope; reload(); } }">
        <ToggleGroupItem v-for="s in availableScopes" :key="s" :value="s" class="px-3">
          {{ t(`sharedMemory.scopes.${s}`) }}
        </ToggleGroupItem>
      </ToggleGroup>
      <GsSearchSelect v-if="scope === 'agent'" v-model="agentId" :options="agentOptions" :placeholder="t('sharedMemory.chooseAgent')" @update:model-value="reload" />
      <ToggleGroup type="single" variant="outline" size="sm" :model-value="status" @update:model-value="(v) => { if (v) { status = v as typeof status; reload(); } }">
        <ToggleGroupItem value="active" class="px-3">{{ t('sharedMemory.statusActive') }}</ToggleGroupItem>
        <ToggleGroupItem value="pending" class="px-3">
          {{ t('sharedMemory.statusPending') }}
          <Badge variant="warning" v-if="pendingCount > 0" class="count-tag">
            {{ pendingCount }}
          </Badge>
        </ToggleGroupItem>
        <ToggleGroupItem value="archived" class="px-3">{{ t('sharedMemory.statusArchived') }}</ToggleGroupItem>
      </ToggleGroup>
    </div>

    <p v-if="scope === 'agent' && !agentId" class="hint">{{ t('sharedMemory.pickAgentHint') }}</p>

    <template v-else>
      <div v-if="status === 'active'" class="add-row">
        <GsSelect v-model="draft.kind" :options="kindOptions" />
        <Input v-model="draft.content" :placeholder="t(`sharedMemory.addPlaceholder.${scope}`)" :maxlength="300" @keydown.enter="add" />
        <Button :disabled="(!draft.content.trim()) || (adding)" @click="add"><Spinner v-if="adding" />
          {{ t('sharedMemory.add') }}
        </Button>
      </div>

      <div class="relative">
        <EmptyState
          v-if="!loading && items.length === 0"
          compact
          illustration="31"
          :title="t(`sharedMemory.empty.${status}`)"
        />
        <ul v-else class="item-list">
          <li v-for="item in items" :key="item.id" class="item">
            <div class="item-body">
              <Badge variant="secondary">{{ t(`sharedMemory.kinds.${item.kind}`) }}</Badge>
              <span v-if="editingId !== item.id" class="item-content">{{ item.content }}</span>
              <Input v-model="editContent" v-else :maxlength="300" @keydown.enter="saveEdit(item)" />
              <span class="item-meta">{{ originLabel(item) }}</span>
            </div>
            <div class="item-actions">
              <template v-if="status === 'pending'">
                <Button variant="outline" size="sm" @click="confirm(item)" class="border-primary text-primary hover:text-primary">
                  {{ t('sharedMemory.approve') }}
                </Button>
                <Button variant="ghost" size="sm" @click="reject(item)" class="text-destructive hover:text-destructive">
                  {{ t('sharedMemory.reject') }}
                </Button>
              </template>
              <template v-else-if="editingId === item.id">
                <Button size="sm" @click="saveEdit(item)">{{ t('common.save') }}</Button>
                <Button variant="ghost" size="sm" @click="editingId = ''">{{ t('common.cancel') }}</Button>
              </template>
              <template v-else>
                <Button variant="ghost" size="icon-sm" :title="t('common.edit')" @click="startEdit(item)"><AppIcon name="edit" />
                  
                </Button>
                <GsConfirm :content="t('sharedMemory.deleteConfirm')" @confirm="remove(item)">
                  <Button variant="ghost" size="icon-sm" :title="t('common.delete')" class="text-destructive hover:text-destructive"><AppIcon name="delete" />
                    
                  </Button>
                </GsConfirm>
              </template>
            </div>
          </li>
        </ul>
      <div v-if="loading" class="absolute inset-0 z-[1] grid place-items-center bg-background/60"><Spinner /></div></div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  confirmSharedMemoryItem,
  createSharedMemoryItem,
  deleteSharedMemoryItem,
  listSharedMemoryItems,
  rejectSharedMemoryItem,
  updateSharedMemoryItem,
  type MemoryItem,
  type MemoryKind,
  type MemoryStatus,
  type SharedMemoryScope,
} from '@/api/memory'
import { listAgents, type CustomAgent } from '@/api/agent'
import EmptyState from '@/components/EmptyState.vue'

const props = defineProps<{
  /** Shared scopes the workspace turned on. */
  scopes: SharedMemoryScope[]
}>()

const { t } = useI18n()

const scope = ref<SharedMemoryScope>(props.scopes[0] || 'workspace')
const status = ref<MemoryStatus>('active')
const agentId = ref('')
const agents = ref<CustomAgent[]>([])
const items = ref<MemoryItem[]>([])
const pendingCount = ref(0)
const loading = ref(false)
const adding = ref(false)
const editingId = ref('')
const editContent = ref('')
const draft = reactive<{ kind: MemoryKind; content: string }>({ kind: 'fact', content: '' })

const availableScopes = computed(() => props.scopes)
const agentOptions = computed(() => agents.value.map((a) => ({ label: a.name, value: a.id })))
const kindOptions = computed(() =>
  (['fact', 'preference', 'task'] as MemoryKind[]).map((k) => ({ label: t(`sharedMemory.kinds.${k}`), value: k })),
)
const ref_ = computed(() => (scope.value === 'agent' ? agentId.value : undefined))

function errorMessage(err: any): string {
  return err?.message || err?.error?.message || t('sharedMemory.genericError')
}

function originLabel(item: MemoryItem) {
  return t(`sharedMemory.origins.${item.origin}`)
}

async function reload() {
  editingId.value = ''
  if (scope.value === 'agent' && !agentId.value) {
    items.value = []
    return
  }
  loading.value = true
  try {
    const [list, pending] = await Promise.all([
      listSharedMemoryItems(scope.value, { ref: ref_.value, status: status.value }),
      listSharedMemoryItems(scope.value, { ref: ref_.value, status: 'pending', limit: 1 }),
    ])
    items.value = list.data || []
    pendingCount.value = pending.total || 0
  } catch (err) {
    items.value = []
    toast.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

async function add() {
  if (!draft.content.trim()) return
  adding.value = true
  try {
    await createSharedMemoryItem(scope.value, ref_.value, {
      kind: draft.kind,
      content: draft.content.trim(),
      importance: 4,
    })
    draft.content = ''
    await reload()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    adding.value = false
  }
}

function startEdit(item: MemoryItem) {
  editingId.value = item.id
  editContent.value = item.content
}

async function saveEdit(item: MemoryItem) {
  try {
    await updateSharedMemoryItem(scope.value, ref_.value, item.id, {
      content: editContent.value.trim(),
      importance: item.importance,
    })
    await reload()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function remove(item: MemoryItem) {
  try {
    await deleteSharedMemoryItem(scope.value, ref_.value, item.id)
    await reload()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function confirm(item: MemoryItem) {
  try {
    await confirmSharedMemoryItem(scope.value, ref_.value, item.id)
    toast.success(t('sharedMemory.approved'))
    await reload()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function reject(item: MemoryItem) {
  try {
    await rejectSharedMemoryItem(scope.value, ref_.value, item.id)
    await reload()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function loadAgents() {
  try {
    const res = await listAgents()
    agents.value = (res.data || []).filter((a) => !a.is_builtin)
  } catch {
    agents.value = []
  }
}

watch(
  () => props.scopes,
  (next) => {
    if (!next.includes(scope.value) && next[0]) {
      scope.value = next[0]
      reload()
    }
  },
)

onMounted(async () => {
  if (props.scopes.includes('agent')) await loadAgents()
  await reload()
})
</script>

<style lang="less" scoped>
.shared-memory-manager {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.manager-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.count-tag {
  margin-left: 4px;
}

.hint {
  margin: 0;
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-sm);
}

.add-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.item-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-lg);
}

.item-body {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.item-content {
  flex: 1;
  min-width: 0;
  word-break: break-word;
}

.item-meta {
  flex-shrink: 0;
  font-size: var(--app-text-xs);
  color: var(--td-text-color-placeholder);
}

.item-actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}

@media (max-width: 640px) {
  .add-row,
  .item {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
