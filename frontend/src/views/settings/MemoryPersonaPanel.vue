<template>
  <div v-if="enabled" class="persona-panel">
    <div class="persona-header">
      <div>
        <h3>{{ team ? t('memoryLayer3.teamTitle') : t('memoryLayer3.title') }}</h3>
        <p class="desc">{{ team ? t('memoryLayer3.teamDescription') : t('memoryLayer3.description') }}</p>
      </div>
      <div v-if="!editing" class="persona-actions">
        <Button variant="outline" size="sm" :disabled="loading" @click="startEdit"><AppIcon name="edit" />
          
          {{ t('memoryLayer3.edit') }}
        </Button>
        <GsConfirm v-if="persona?.edited_at" :content="t('memoryLayer3.rebuildEditedConfirm')" :confirm-text="t('memoryLayer3.rebuild')" :cancel-text="t('common.cancel')" @confirm="rebuild">
          <Button variant="outline" size="sm" :disabled="rebuilding"><Spinner v-if="rebuilding" /><AppIcon v-else name="refresh" />
            
            {{ t('memoryLayer3.rebuild') }}
          </Button>
        </GsConfirm>
        <Button variant="outline" size="sm" :disabled="rebuilding" v-else @click="rebuild"><Spinner v-if="rebuilding" /><AppIcon v-else name="refresh" />
          
          {{ t('memoryLayer3.rebuild') }}
        </Button>
        <GsConfirm v-if="persona?.content" :content="t('memoryLayer3.deleteConfirm')" :confirm-text="t('memoryLayer3.delete')" destructive :cancel-text="t('common.cancel')" @confirm="remove">
          <Button variant="ghost" size="sm" class="text-destructive hover:text-destructive"><AppIcon name="delete" />
            
            {{ t('memoryLayer3.delete') }}
          </Button>
        </GsConfirm>
      </div>
    </div>

    <Alert v-if="persona?.last_error" class="persona-alert border-warning/40 bg-warning/5 text-warning [&>svg]:text-warning"><AppIcon name="error-circle" /><AlertDescription>{{ t('memoryLayer3.lastError', { message: persona.last_error }) }}</AlertDescription></Alert>

    <div class="relative">
      <template v-if="editing">
        <Textarea v-model="draft" rows="8" :maxlength="4000" :placeholder="t('memoryLayer3.placeholder')" class="max-h-[544px]" />
        <p class="desc hint">{{ t('memoryLayer3.editHint') }}</p>
        <div class="persona-edit-actions">
          <Button variant="outline" size="sm" @click="editing = false">{{ t('common.cancel') }}</Button>
          <Button size="sm" :disabled="saving" @click="save"><Spinner v-if="saving" />{{ t('memoryLayer3.save') }}</Button>
        </div>
      </template>
      <template v-else>
        <p v-if="!loading && !persona?.content" class="desc empty">
          {{ team ? t('memoryLayer3.teamEmpty') : t('memoryLayer3.empty') }}
        </p>
        <div v-else-if="persona?.content" class="persona-card">
          <div class="persona-meta">
            <Badge variant="warning" v-if="persona.edited_at">
              {{ t('memoryLayer3.editedTag') }}
            </Badge>
            <span v-else-if="persona.built_at" class="desc">
              {{ t('memoryLayer3.builtAt', { date: formatDate(persona.built_at) }) }}
            </span>
          </div>
          <div class="persona-content">{{ persona.content }}</div>
        </div>
      </template>
    <div v-if="loading" class="absolute inset-0 z-[1] grid place-items-center bg-background/60"><Spinner /></div></div>
  </div>
</template>

<script setup lang="ts">
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  deleteMemoryPersona,
  getMemoryPersona,
  getTenantMemoryConfig,
  rebuildMemoryPersona,
  updateMemoryPersona,
  type MemoryPersona,
} from '@/api/memory'

const props = defineProps<{
  /** The team's operating doctrine (admins) instead of the caller's own profile. */
  team?: boolean
}>()

const { t, locale } = useI18n()
const persona = ref<MemoryPersona | null>(null)
const enabled = ref(false)
const loading = ref(true)
const rebuilding = ref(false)
const saving = ref(false)
const editing = ref(false)
const draft = ref('')

const formatDate = (value: string) =>
  new Date(value).toLocaleString(String(locale.value || 'fr-FR'), { dateStyle: 'medium', timeStyle: 'short' })

async function load() {
  loading.value = true
  try {
    const cfg = await getTenantMemoryConfig().catch(() => null)
    const policy = cfg?.data?.persona
    enabled.value = !!(cfg?.data?.enabled && (props.team ? policy?.team : policy?.enabled))
    if (!enabled.value) return
    persona.value = (await getMemoryPersona(props.team)).data || null
  } catch {
    persona.value = null
  } finally {
    loading.value = false
  }
}

function startEdit() {
  draft.value = persona.value?.content || ''
  editing.value = true
}

async function save() {
  saving.value = true
  try {
    persona.value = (await updateMemoryPersona(draft.value, props.team)).data
    editing.value = false
    toast.success(t('memoryLayer3.saved'))
  } catch (err: any) {
    toast.error(err?.message || t('memoryLayer3.genericError'))
  } finally {
    saving.value = false
  }
}

async function rebuild() {
  rebuilding.value = true
  try {
    await rebuildMemoryPersona(props.team)
    toast.success(t('memoryLayer3.rebuildQueued'))
  } catch (err: any) {
    toast.error(err?.message || t('memoryLayer3.genericError'))
  } finally {
    rebuilding.value = false
  }
}

async function remove() {
  try {
    await deleteMemoryPersona(props.team)
    persona.value = null
    toast.success(t('memoryLayer3.deleted'))
  } catch (err: any) {
    toast.error(err?.message || t('memoryLayer3.genericError'))
  }
}

onMounted(load)
defineExpose({ reload: load })
</script>

<style lang="less" scoped>
.persona-panel {
  margin: 8px 0 16px;
}

.persona-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;

  h3 {
    margin: 0 0 4px;
    font-size: var(--app-text-base);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }
}

.persona-actions,
.persona-edit-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  flex-shrink: 0;
}

.persona-edit-actions {
  justify-content: flex-end;
  margin-top: 8px;
}

.persona-alert {
  margin-bottom: 10px;
}

.desc {
  margin: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);

  &.empty {
    color: var(--td-text-color-placeholder);
  }

  &.hint {
    margin-top: 6px;
  }
}

.persona-card {
  padding: 12px 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-lg);
  background: var(--td-bg-color-container);
}

.persona-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.persona-content {
  white-space: pre-wrap;
  font-size: var(--app-text-sm);
  line-height: 1.6;
  color: var(--td-text-color-primary);
}

@media (max-width: 640px) {
  .persona-header {
    flex-direction: column;
  }
}
</style>
