<template>
  <div class="gs-ui projects-manager">
    <div class="channels-header">
      <span class="channels-title">{{ t('memoryLayer2.projectsTitle') }}</span>
      <span class="channels-count">{{ projects.length }}</span>
    </div>

    <div class="relative channels-loading-wrap">
      <div v-if="!loading" class="channel-grid">
        <button
          v-for="p in projects"
          :key="p.id"
          type="button"
          class="channel-card channel-card--clickable"
          @click="openEdit(p)"
        >
          <div class="channel-card__badge project-badge"><AppIcon name="folder" /></div>
          <div class="channel-card__body">
            <div class="channel-card__header">
              <h3 class="channel-card__title">{{ p.name }}</h3>
              <Badge variant="destructive" v-if="p.last_error">
                {{ t('memoryLayer2.tagError') }}
              </Badge>
              <Badge variant="warning" v-else-if="p.pending_since">
                {{ t('memoryLayer2.tagUpdating') }}
              </Badge>
            </div>
            <span class="channel-card__agent-name">
              {{ agentName(p.agent_id) || t('memoryLayer2.noAgent') }} ·
              {{ t('memoryLayer2.conversationsCount', { count: p.session_count }) }}
            </span>
          </div>
        </button>

        <button type="button" class="channel-card channel-card--add" @click="openCreate">
          <span class="channel-card__badge" aria-hidden="true"><AppIcon name="add" /></span>
          <div class="channel-card__body">
            <div class="channel-card__header">
              <span class="channel-card__title">{{ t('memoryLayer2.addProject') }}</span>
            </div>
          </div>
          <span class="channel-card__actions channel-card__actions--spacer" aria-hidden="true" />
        </button>
      </div>
    <div v-if="loading" class="absolute inset-0 z-[1] grid place-items-center bg-background/60"><Spinner /></div></div>

    <SettingDrawer
      v-model:visible="drawerVisible"
      :title="editing ? form.name || t('memoryLayer2.project') : t('memoryLayer2.addProject')"
      :description="t('memoryLayer2.drawerDescription')"
      storage-key="setting-drawer:memory-project"
      width="640px"
      :confirm-loading="saving"
      :confirm-text="t('common.save')"
      :confirm-disabled="!form.name.trim()"
      @confirm="save"
      @cancel="drawerVisible = false"
    >
      <template #headerIcon><AppIcon name="folder" /></template>
      <template v-if="editing" #footer-left>
        <GsConfirm :content="t('memoryLayer2.deleteConfirm')" @confirm="remove">
          <Button variant="outline" class="text-destructive hover:text-destructive">{{ t('common.delete') }}</Button>
        </GsConfirm>
      </template>

      <section class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ t('memoryLayer2.sectionProject') }}</h4>
        <div class="form-item">
          <label class="form-label required">{{ t('memoryLayer2.name') }}</label>
          <Input v-model="form.name" :maxlength="200" :placeholder="t('memoryLayer2.namePlaceholder')" />
        </div>
        <div class="form-item">
          <label class="form-label">{{ t('memoryLayer2.description') }}</label>
          <Textarea v-model="form.description" rows="2" :placeholder="t('memoryLayer2.descriptionPlaceholder')" class="max-h-[104px]" />
        </div>
        <div class="form-item">
          <label class="form-label">{{ t('memoryLayer2.agent') }}</label>
          <GsSearchSelect v-model="form.agent_id" :options="agentOptions" :placeholder="t('memoryLayer2.agentPlaceholder')" />
          <p class="form-desc">{{ t('memoryLayer2.agentDescription') }}</p>
        </div>
      </section>

      <section class="setting-drawer__section">
        <div class="brief-head">
          <h4 class="setting-drawer__section-title">{{ t('memoryLayer2.brief') }}</h4>
          <Button variant="outline" size="sm" :disabled="rebuilding" v-if="editing" @click="rebuild"><Spinner v-if="rebuilding" /><AppIcon v-else name="refresh" />
            
            {{ t('memoryLayer2.regenerate') }}
          </Button>
        </div>
        <Alert variant="destructive" v-if="current?.last_error"><AppIcon name="close-circle" /><AlertDescription>{{ current.last_error }}</AlertDescription></Alert>
        <p class="form-desc">
          {{ t('memoryLayer2.briefDescription') }}
          <template v-if="current?.brief_updated_at">
            {{ t('memoryLayer2.briefUpdated', { date: formatDate(current.brief_updated_at) }) }}
          </template>
        </p>
        <Textarea v-model="form.brief" rows="8" :maxlength="8000" :placeholder="t('memoryLayer2.briefPlaceholder')" class="brief-input max-h-[456px]" />
      </section>

      <section v-if="editing && sessionIds.length > 0" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">
          {{ t('memoryLayer2.linkedConversations', { count: sessionIds.length }) }}
        </h4>
        <ul class="session-list">
          <li v-for="sid in sessionIds" :key="sid">
            <span class="mono">{{ sid }}</span>
            <Button variant="ghost" size="sm" @click="unlink(sid)" class="text-destructive hover:text-destructive">
              {{ t('memoryLayer2.unlink') }}
            </Button>
          </li>
        </ul>
      </section>
    </SettingDrawer>
  </div>
</template>

<script setup lang="ts">
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SettingDrawer from '@/components/settings/SettingDrawer.vue'
import {
  createMemoryProject,
  deleteMemoryProject,
  getMemoryProject,
  listMemoryProjects,
  rebuildMemoryProjectBrief,
  unlinkMemoryProjectSession,
  updateMemoryProject,
  type MemoryProject,
} from '@/api/memory'
import { listAgents, type CustomAgent } from '@/api/agent'

const { t, locale } = useI18n()

const projects = ref<MemoryProject[]>([])
const agents = ref<CustomAgent[]>([])
const loading = ref(true)
const drawerVisible = ref(false)
const editing = ref(false)
const saving = ref(false)
const rebuilding = ref(false)
const current = ref<MemoryProject | null>(null)
const sessionIds = ref<string[]>([])
const originalBrief = ref('')
const form = reactive({ name: '', description: '', agent_id: '', brief: '' })

const agentOptions = computed(() => agents.value.map((a) => ({ label: a.name, value: a.id })))

function agentName(id: string) {
  return agents.value.find((a) => a.id === id)?.name || ''
}

function errorMessage(err: any) {
  return err?.message || err?.error?.message || t('memoryLayer2.genericError')
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleString(locale.value)
}

async function load() {
  loading.value = true
  try {
    const [list, agentList] = await Promise.all([listMemoryProjects(), listAgents().catch(() => null)])
    projects.value = list.data || []
    agents.value = (agentList?.data || []).filter((a) => !a.is_builtin)
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = false
  current.value = null
  sessionIds.value = []
  Object.assign(form, { name: '', description: '', agent_id: '', brief: '' })
  originalBrief.value = ''
  drawerVisible.value = true
}

async function openEdit(p: MemoryProject) {
  editing.value = true
  current.value = p
  Object.assign(form, { name: p.name, description: p.description, agent_id: p.agent_id, brief: p.brief })
  originalBrief.value = p.brief
  sessionIds.value = []
  drawerVisible.value = true
  try {
    const res = await getMemoryProject(p.id)
    current.value = res.data.project
    sessionIds.value = res.data.session_ids || []
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function save() {
  saving.value = true
  const body = {
    name: form.name.trim(),
    description: form.description.trim(),
    agent_id: form.agent_id || '',
    // Send the brief only when it was changed, so an edit never overwrites a fresher automatic one.
    ...(form.brief !== originalBrief.value ? { brief: form.brief } : {}),
  }
  try {
    if (editing.value && current.value) {
      await updateMemoryProject(current.value.id, body)
    } else {
      await createMemoryProject(body)
    }
    toast.success(t('memoryLayer2.saved'))
    drawerVisible.value = false
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!current.value) return
  try {
    await deleteMemoryProject(current.value.id)
    drawerVisible.value = false
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function rebuild() {
  if (!current.value) return
  rebuilding.value = true
  try {
    await rebuildMemoryProjectBrief(current.value.id)
    toast.success(t('memoryLayer2.regenerateQueued'))
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    rebuilding.value = false
  }
}

async function unlink(sessionId: string) {
  if (!current.value) return
  try {
    await unlinkMemoryProjectSession(current.value.id, sessionId)
    sessionIds.value = sessionIds.value.filter((s) => s !== sessionId)
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

onMounted(load)
</script>

<style lang="less" scoped>
@import '@/components/css/channel-panel-list.less';

.projects-manager {
  display: flex;
  flex-direction: column;
}

.project-badge {
  color: var(--td-brand-color);
}

.brief-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.brief-input :deep(textarea) {
  font-family: var(--app-font-family-mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: var(--app-text-sm);
}

.form-label {
  display: block;
  margin-bottom: 6px;
  font-size: var(--app-text-md);
  font-weight: 500;
  color: var(--td-text-color-primary);

  &.required::after {
    content: ' *';
    color: var(--td-error-color);
  }
}

.form-desc {
  margin: 4px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.45;
  color: var(--td-text-color-placeholder);
}

.session-list {
  list-style: none;
  margin: 0;
  padding: 0;

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 4px 0;
  }
}

.mono {
  font-family: var(--app-font-family-mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}
</style>
