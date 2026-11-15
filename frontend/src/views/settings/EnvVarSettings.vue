<template>
  <div class="gs-ui env-settings">
    <div class="section-header">
      <div class="section-header__titlewrap">
        <h2>{{ envText('title') }}</h2>
        <HoverCard :open-delay="100" :close-delay="100">
          <HoverCardTrigger as-child>
            <button type="button" class="hint-trigger" :aria-label="envText('helpAria')">
              <CircleHelpIcon class="size-4" aria-hidden="true" />
            </button>
          </HoverCardTrigger>
          <HoverCardContent side="bottom" align="start" class="w-auto max-w-[380px]">
            <div class="hint-popover">
              <div class="hint-popover__block">
                <p class="hint-popover__title">{{ t('envVarSettings.introPersonalTitle') }}</p>
                <p class="hint-popover__text">{{ t('envVarSettings.introPersonalBody') }}</p>
              </div>
              <div class="hint-popover__block">
                <p class="hint-popover__title">{{ t('envVarSettings.introRuntimeTitle') }}</p>
                <p class="hint-popover__text">{{ envText('introRuntimeBody') }}</p>
              </div>
            </div>
          </HoverCardContent>
        </HoverCard>
      </div>
      <p class="section-description">{{ envText('description') }}</p>
    </div>

    <p v-if="loading" class="env-state">{{ t('envVarSettings.loading') }}</p>

    <div v-else-if="loadError" class="env-state env-state--error">
      <p class="env-state__text">{{ loadError }}</p>
      <Button variant="outline" size="sm" @click="load()">
        {{ t('envVarSettings.retry') }}
      </Button>
    </div>

    <div v-else-if="groups.length === 0" class="env-empty">
      <p class="env-empty__title">{{ t('envVarSettings.noConfigTitle') }}</p>
      <p class="env-empty__desc">{{ t('envVarSettings.noConfigDescription') }}</p>
    </div>

    <template v-else>
      <section class="env-section">
        <header class="env-section__head">
          <h3>{{ t('envVarSettings.skillTitle') }}</h3>
          <p>{{ t('envVarSettings.skillHint') }}</p>
        </header>

        <div v-if="skillCards.length === 0" class="env-empty env-empty--soft">
          <p class="env-empty__title">{{ t('envVarSettings.skillEmptyTitle') }}</p>
          <p class="env-empty__desc">{{ t('envVarSettings.skillEmptyDesc') }}</p>
        </div>

        <div v-else class="env-skill-list">
          <article v-for="card in skillCards" :key="`${card.sandbox_config_id}:${card.skill.skill_id}`" class="env-skill-card">
            <header class="env-skill-card__head">
              <div class="env-skill-card__identity">
                <div class="env-skill-card__title">
                  <AppIcon :name="SKILL_ICON" :size="16" class="env-group__icon" />
                  <h4>{{ card.skill.skill_name || card.skill.skill_id }}</h4>
                  <span
                    v-if="multipleSandboxes"
                    class="env-skill-card__sandbox"
                    :title="t('envVarSettings.skillOnSandbox', { name: card.sandbox_config_name })"
                  >
                    {{ card.sandbox_config_name }}
                  </span>
                </div>
                <p v-if="card.skill.description" class="env-group__desc" :title="card.skill.description">
                  {{ card.skill.description }}
                </p>
              </div>
              <span
                class="env-skill-card__status"
                :class="blockingVarCount(card.skill.vars) ? 'is-needs' : 'is-ready'"
              >
                {{
                  blockingVarCount(card.skill.vars)
                    ? t('envVarSettings.skillNeedsCount', { count: blockingVarCount(card.skill.vars) })
                    : t('envVarSettings.skillReady')
                }}
              </span>
            </header>

            <ul class="env-secret-rows">
              <li
                v-for="entry in card.skill.vars"
                :key="entry.name"
                class="env-kv"
                :class="{ 'is-editing': isEditing(skillKey(card.skill.skill_id, entry.name)) }"
              >
                <div class="env-kv__head">
                  <div class="env-kv__key">
                    <div class="env-secret__meta">
                      <code>{{ entry.name }}</code>
                      <span v-if="entry.required" class="env-tag env-tag--required">
                        {{ t('envVarSettings.requiredTag') }}
                      </span>
                      <span v-if="statusOf(entry).key === 'workspace'" class="env-tag env-tag--workspace">
                        {{ t(STATUS_LABEL.workspace) }}
                      </span>
                    </div>
                    <p v-if="entry.description" class="env-secret__desc" :title="entry.description">
                      {{ entry.description }}
                    </p>
                    <p v-if="entry.updated_at" class="env-secret__when">
                      {{ t('envVarSettings.updatedAt', { time: formatTime(entry.updated_at) }) }}
                    </p>
                  </div>
                  <div v-if="!isEditing(skillKey(card.skill.skill_id, entry.name))" class="env-kv__actions">
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      class="text-primary hover:text-primary"
                      :title="
                        statusOf(entry).key === 'unset'
                          ? t('envVarSettings.setValue')
                          : t('envVarSettings.replaceValue')
                      "
                      :aria-label="
                        statusOf(entry).key === 'unset'
                          ? t('envVarSettings.setValue')
                          : t('envVarSettings.replaceValue')
                      "
                      @click="startEdit(skillKey(card.skill.skill_id, entry.name))"
                    >
                      <KeyRoundIcon aria-hidden="true" />
                    </Button>
                    <GsConfirm
                      v-if="statusOf(entry).key === 'user'"
                      :content="t('envVarSettings.clearConfirm', { name: entry.name })"
                      :confirm-text="t('envVarSettings.clear')"
                      :cancel-text="t('common.cancel')"
                      destructive
                      :disabled="busyKey === skillKey(card.skill.skill_id, entry.name)"
                      @confirm="deleteSkill(card.skill.skill_id, entry.name)"
                    >
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                        :title="t('envVarSettings.clear')"
                        :aria-label="t('envVarSettings.clear')"
                        :disabled="busyKey === skillKey(card.skill.skill_id, entry.name)"
                      >
                        <Spinner v-if="busyKey === skillKey(card.skill.skill_id, entry.name)" />
                        <Trash2Icon v-else aria-hidden="true" />
                      </Button>
                    </GsConfirm>
                  </div>
                </div>
                <div v-if="isEditing(skillKey(card.skill.skill_id, entry.name))" class="env-kv__editor">
                  <Input
                    ref="editorInput"
                    :model-value="drafts[skillKey(card.skill.skill_id, entry.name)] ?? ''"
                    type="password"
                    autocomplete="new-password"
                    :name="`wk-me-${card.skill.skill_id}-${entry.name.length}`"
                    spellcheck="false"
                    data-lpignore="true"
                    data-1p-ignore="true"
                    data-bwignore="true"
                    :aria-label="entry.name"
                    :placeholder="
                      statusOf(entry).key === 'unset'
                        ? t('envVarSettings.valuePlaceholder')
                        : t('envVarSettings.storedPlaceholder')
                    "
                    class="h-8"
                    @update:model-value="(v) => setDraft(skillKey(card.skill.skill_id, entry.name), String(v))"
                    @keydown.enter.prevent="saveSkill(card.skill, entry)"
                  />
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-primary hover:text-primary"
                    :title="t('envVarSettings.save')"
                    :aria-label="t('envVarSettings.save')"
                    :disabled="busyKey === skillKey(card.skill.skill_id, entry.name)"
                    @click="saveSkill(card.skill, entry)"
                  >
                    <Spinner v-if="busyKey === skillKey(card.skill.skill_id, entry.name)" />
                    <CheckIcon v-else aria-hidden="true" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-muted-foreground"
                    :title="t('common.cancel')"
                    :aria-label="t('common.cancel')"
                    @click="cancelEdit(skillKey(card.skill.skill_id, entry.name))"
                  >
                    <XIcon aria-hidden="true" />
                  </Button>
                </div>
              </li>
            </ul>
          </article>
        </div>
      </section>

      <section class="env-section env-section--aside">
        <header class="env-section__head env-section__head--row">
          <div>
            <h3>{{ envText('sandboxTitle') }}</h3>
            <p>{{ envText('sandboxHint') }}</p>
          </div>
          <Button
            v-if="!addingSandbox"
            variant="ghost"
            size="icon-sm"
            class="text-muted-foreground"
            :title="t('envVarSettings.addRow')"
            :aria-label="t('envVarSettings.addRow')"
            @click="startAddSandbox"
          >
            <PlusIcon aria-hidden="true" />
          </Button>
        </header>

        <div v-if="addingSandbox" class="env-composer">
          <GsSelect
            v-if="multipleSandboxes"
            v-model="sandboxDraft.configId"
            :options="sandboxOptions"
            :placeholder="t('envVarSettings.sandboxPick')"
            :aria-label="t('envVarSettings.sandboxPick')"
            size="sm"
            class="env-composer__sandbox"
          />
          <div class="env-new-row">
            <Input
              v-model="sandboxDraft.name"
              autocomplete="off"
              :placeholder="t('envVarSettings.namePlaceholder')"
              :aria-label="t('envVarSettings.namePlaceholder')"
              :aria-invalid="sandboxDraft.name && !isValidEnvName(sandboxDraft.name) ? true : undefined"
              class="env-new-row__name h-8"
            />
            <Input
              v-model="sandboxDraft.value"
              type="password"
              autocomplete="new-password"
              :placeholder="t('envVarSettings.valuePlaceholder')"
              :aria-label="t('envVarSettings.valuePlaceholder')"
              class="env-new-row__value h-8"
            />
            <Button
              variant="ghost"
              size="icon-sm"
              class="text-primary hover:text-primary"
              :title="t('envVarSettings.save')"
              :aria-label="t('envVarSettings.save')"
              :disabled="busyKey === 'sandbox-new'"
              @click="saveNewSandboxRow"
            >
              <Spinner v-if="busyKey === 'sandbox-new'" />
              <CheckIcon v-else aria-hidden="true" />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              class="text-muted-foreground"
              :title="t('common.cancel')"
              :aria-label="t('common.cancel')"
              @click="cancelAddSandbox"
            >
              <XIcon aria-hidden="true" />
            </Button>
          </div>
          <p class="env-sandbox-card__empty">{{ t('envVarSettings.nameRule') }}</p>
        </div>

        <div v-if="sandboxCards.length" class="env-sandbox-list">
          <article v-for="group in sandboxCards" :key="group.sandbox_config_id" class="env-sandbox-card">
            <div class="env-skill-card__title">
              <svg class="env-group__icon" width="16" height="16" viewBox="0 0 18 18" fill="none" aria-hidden="true">
                <rect x="2.5" y="3" width="13" height="12" rx="2" stroke="currentColor" stroke-width="1.2" fill="none" />
                <path d="M2.5 6.5h13" stroke="currentColor" stroke-width="1.2" />
                <path d="M5.5 10h4M5.5 12.5h2.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
              </svg>
              <h4>{{ configLabel(group, t('settings.skills.hostTarget')) }}</h4>
            </div>
            <p v-if="group.description" class="env-group__desc" :title="group.description">
              {{ group.description }}
            </p>
            <ul class="env-sandbox-rows">
              <li
                v-for="entry in group.vars"
                :key="entry.name"
                class="env-kv"
                :class="{ 'is-editing': isEditing(sandboxKey(group.sandbox_config_id, entry.name)) }"
              >
                <div class="env-kv__head">
                  <div class="env-kv__key">
                    <code>{{ entry.name }}</code>
                    <p v-if="entry.updated_at" class="env-secret__when">
                      {{ t('envVarSettings.updatedAt', { time: formatTime(entry.updated_at) }) }}
                    </p>
                  </div>
                  <div
                    v-if="!isEditing(sandboxKey(group.sandbox_config_id, entry.name))"
                    class="env-kv__actions"
                  >
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      class="text-primary hover:text-primary"
                      :title="t('envVarSettings.replaceValue')"
                      :aria-label="t('envVarSettings.replaceValue')"
                      @click="startEdit(sandboxKey(group.sandbox_config_id, entry.name))"
                    >
                      <KeyRoundIcon aria-hidden="true" />
                    </Button>
                    <GsConfirm
                      :content="envText('deleteConfirm', { name: entry.name })"
                      :confirm-text="t('envVarSettings.delete')"
                      :cancel-text="t('common.cancel')"
                      destructive
                      :disabled="busyKey === sandboxKey(group.sandbox_config_id, entry.name)"
                      @confirm="deleteSandbox(group.sandbox_config_id, entry.name)"
                    >
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                        :title="t('envVarSettings.delete')"
                        :aria-label="t('envVarSettings.delete')"
                        :disabled="busyKey === sandboxKey(group.sandbox_config_id, entry.name)"
                      >
                        <Spinner v-if="busyKey === sandboxKey(group.sandbox_config_id, entry.name)" />
                        <Trash2Icon v-else aria-hidden="true" />
                      </Button>
                    </GsConfirm>
                  </div>
                </div>
                <div
                  v-if="isEditing(sandboxKey(group.sandbox_config_id, entry.name))"
                  class="env-kv__editor"
                >
                  <Input
                    ref="editorInput"
                    :model-value="drafts[sandboxKey(group.sandbox_config_id, entry.name)] ?? ''"
                    type="password"
                    autocomplete="new-password"
                    :name="`wk-sb-${group.sandbox_config_id.slice(0, 8)}`"
                    spellcheck="false"
                    data-lpignore="true"
                    data-1p-ignore="true"
                    data-bwignore="true"
                    :aria-label="entry.name"
                    :placeholder="t('envVarSettings.storedPlaceholder')"
                    class="h-8"
                    @update:model-value="(v) => setDraft(sandboxKey(group.sandbox_config_id, entry.name), String(v))"
                    @keydown.enter.prevent="saveSandbox(group, entry.name)"
                  />
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-primary hover:text-primary"
                    :title="t('envVarSettings.save')"
                    :aria-label="t('envVarSettings.save')"
                    :disabled="busyKey === sandboxKey(group.sandbox_config_id, entry.name)"
                    @click="saveSandbox(group, entry.name)"
                  >
                    <Spinner v-if="busyKey === sandboxKey(group.sandbox_config_id, entry.name)" />
                    <CheckIcon v-else aria-hidden="true" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-muted-foreground"
                    :title="t('common.cancel')"
                    :aria-label="t('common.cancel')"
                    @click="cancelEdit(sandboxKey(group.sandbox_config_id, entry.name))"
                  >
                    <XIcon aria-hidden="true" />
                  </Button>
                </div>
              </li>
            </ul>
          </article>
        </div>
        <p v-else-if="!addingSandbox" class="env-sandbox-card__empty">
          {{ t('envVarSettings.sandboxEmpty') }}
        </p>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { CheckIcon, CircleHelpIcon, KeyRoundIcon, PlusIcon, Trash2Icon, XIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Button } from '@/components/ui/button'
import { HoverCard, HoverCardContent, HoverCardTrigger } from '@/components/ui/hover-card'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { useI18n } from 'vue-i18n'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { hostSkillsOnly } from '@/utils/skillTarget'
import {
  deleteMySandboxEnv,
  deleteMySkillEnv,
  listMyEnvVars,
  setMySandboxEnv,
  setMySkillEnv,
  type ConfigEnvGroup,
  type EnvVarSource,
  type EnvVarView,
  type SkillEnvGroup,
} from '@/api/env-vars'
import { SKILL_ICON } from '@/types/mention'
import {
  MAX_ENV_VALUE_BYTES,
  MAX_USER_ENV_VARS_PER_SCOPE,
  blockingVarCount,
  canAddEnvVar,
  configLabel,
  isValidEnvName,
  isValidEnvValueLength,
  sandboxGroupsWithVars,
  skillSecretCards,
  sortedConfigGroups,
  statusOf,
} from './envVarState'

const { t, te, locale } = useI18n()
const deploymentCapabilities = useDeploymentCapabilitiesStore()
const hostOnly = computed(() => hostSkillsOnly(
  deploymentCapabilities.isSupported('settings.sandbox.remote'),
  deploymentCapabilities.isSupported('settings.sandbox.host'),
))
function envText(key: string, params: Record<string, unknown> = {}) {
  const hostKey = `envVarSettings.host.${key}`
  if (hostOnly.value && te(hostKey)) return t(hostKey, params)
  return t(`envVarSettings.${key}`, params)
}

const STATUS_LABEL: Record<EnvVarSource, string> = {
  unset: 'envVarSettings.statusUnset',
  workspace: 'envVarSettings.statusWorkspace',
  user: 'envVarSettings.statusUser',
}

const loading = ref(true)
const loadError = ref('')
const groups = ref<ConfigEnvGroup[]>([])

const skillCards = computed(() => skillSecretCards(groups.value, t('settings.skills.hostTarget')))
const sandboxCards = computed(() => sandboxGroupsWithVars(groups.value))
const multipleSandboxes = computed(() => groups.value.length > 1)
const sandboxOptions = computed(() =>
  groups.value.map((group) => ({
    label: configLabel(group, t('settings.skills.hostTarget')),
    value: group.sandbox_config_id,
  })),
)

// Drafts are keyed by scope and name rather than held on the row, so a reload
// cannot silently discard what is half-typed elsewhere on the page.
const drafts = reactive<Record<string, string>>({})
const editingKey = ref('')
// The editor sits inside v-for, so Vue fills this ref with an array of Input components.
const editorInput = ref<unknown>(null)
const addingSandbox = ref(false)
const sandboxDraft = reactive({ configId: '', name: '', value: '' })
const busyKey = ref('')

function skillKey(skillId: string, name: string): string {
  return `skill:${skillId}:${name}`
}

function sandboxKey(configId: string, name: string): string {
  return `sandbox:${configId}:${name}`
}

function setDraft(key: string, value: string) {
  drafts[key] = value ?? ''
}

function isEditing(key: string) {
  return editingKey.value === key
}

async function startEdit(key: string) {
  editingKey.value = key
  await nextTick()
  focusEditor()
}

function focusEditor() {
  const refs = Array.isArray(editorInput.value) ? editorInput.value : [editorInput.value]
  for (const item of refs) {
    const el = (item as { $el?: unknown } | null)?.$el
    if (el instanceof HTMLInputElement && el.isConnected) {
      el.focus()
      return
    }
  }
}

function cancelEdit(key: string) {
  if (editingKey.value === key) editingKey.value = ''
  delete drafts[key]
}

function formatTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString(locale.value)
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await listMyEnvVars()
    groups.value = sortedConfigGroups(res?.data || [])
  } catch (e: any) {
    groups.value = []
    loadError.value = e?.message || envText('loadFailed')
  } finally {
    loading.value = false
  }
}

/** Shared guard for both scopes: a value is required and bounded. */
function rejectBadValue(value: string): boolean {
  if (!value) {
    toast.warning(t('envVarSettings.valueRequired'))
    return true
  }
  if (!isValidEnvValueLength(value)) {
    toast.error(t('envVarSettings.valueTooLong', { max: MAX_ENV_VALUE_BYTES }))
    return true
  }
  return false
}

async function submit(key: string, action: () => Promise<unknown>, successMessage: string) {
  busyKey.value = key
  try {
    await action()
    // Write-only by design: the value is stored and never echoed, so leaving it
    // in the input would keep a secret in the DOM for no benefit.
    delete drafts[key]
    if (editingKey.value === key) editingKey.value = ''
    toast.success(successMessage)
    await load()
  } catch (e: any) {
    toast.error(e?.message || t('envVarSettings.saveFailed'))
  } finally {
    busyKey.value = ''
  }
}

async function saveSkill(skill: SkillEnvGroup, entry: EnvVarView) {
  const key = skillKey(skill.skill_id, entry.name)
  const value = drafts[key] || ''
  if (rejectBadValue(value)) return
  await submit(
    key,
    () => setMySkillEnv(skill.skill_id, entry.name, value),
    t('envVarSettings.saveSuccess'),
  )
}

async function deleteSkill(skillId: string, name: string) {
  await submit(
    skillKey(skillId, name),
    () => deleteMySkillEnv(skillId, name),
    t('envVarSettings.clearSuccess'),
  )
}

async function saveSandbox(group: ConfigEnvGroup, name: string) {
  const key = sandboxKey(group.sandbox_config_id, name)
  const value = drafts[key] || ''
  if (rejectBadValue(value)) return
  await submit(
    key,
    () => setMySandboxEnv(group.sandbox_config_id, name, value),
    t('envVarSettings.saveSuccess'),
  )
}

async function deleteSandbox(configId: string, name: string) {
  await submit(
    sandboxKey(configId, name),
    () => deleteMySandboxEnv(configId, name),
    t('envVarSettings.deleteSuccess'),
  )
}

function startAddSandbox() {
  addingSandbox.value = true
  sandboxDraft.configId = groups.value[0]?.sandbox_config_id || ''
  sandboxDraft.name = ''
  sandboxDraft.value = ''
}

function cancelAddSandbox() {
  addingSandbox.value = false
  sandboxDraft.configId = ''
  sandboxDraft.name = ''
  sandboxDraft.value = ''
}

async function saveNewSandboxRow() {
  const group = groups.value.find((item) => item.sandbox_config_id === sandboxDraft.configId)
  if (!group) {
    toast.warning(t('envVarSettings.sandboxPick'))
    return
  }
  const name = sandboxDraft.name.trim()
  if (!isValidEnvName(name)) {
    toast.error(envText('nameInvalid'))
    return
  }
  if (group.vars?.some((v) => v.name === name)) {
    toast.error(t('envVarSettings.nameDuplicate'))
    return
  }
  if (rejectBadValue(sandboxDraft.value)) return
  if (!canAddEnvVar(group.vars || [], name)) {
    toast.error(t('envVarSettings.tooManyValues', { max: MAX_USER_ENV_VARS_PER_SCOPE }))
    return
  }
  busyKey.value = 'sandbox-new'
  try {
    await setMySandboxEnv(group.sandbox_config_id, name, sandboxDraft.value)
    cancelAddSandbox()
    toast.success(t('envVarSettings.saveSuccess'))
    await load()
  } catch (e: any) {
    toast.error(e?.message || t('envVarSettings.saveFailed'))
  } finally {
    busyKey.value = ''
  }
}

onMounted(() => {
  void load()
})
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.env-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.section-header__titlewrap {
  display: flex;
  align-items: center;
  gap: 6px;
}

.hint-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: none;
  border-radius: calc(var(--radius) - 6px);
  background: transparent;
  color: var(--muted-foreground);
  cursor: help;
  line-height: 1;

  &:hover,
  &:focus-visible {
    color: var(--primary);
  }
}

.hint-popover {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 340px;
}

.hint-popover__title {
  margin: 0;
  color: var(--foreground);
  font-size: var(--app-text-md);
  font-weight: 600;
}

.hint-popover__text {
  margin: 4px 0 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.55;
}

.env-state {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: var(--app-text-md);
  color: var(--muted-foreground);
  margin: 0;
}

.env-state--error .env-state__text {
  margin: 0;
  color: var(--destructive);
}

.env-empty {
  background: var(--muted);
  border-radius: var(--radius);
  padding: 24px;
  text-align: center;
}

.env-empty--soft {
  padding: 16px;
}

.env-empty__title {
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--muted-foreground);
  margin: 0 0 4px 0;
}

.env-empty__desc {
  font-size: var(--app-text-md);
  color: var(--muted-foreground);
  margin: 0;
}

.env-section__head {
  margin-bottom: 12px;

  h3 {
    margin: 0;
    font-size: var(--app-text-lg);
    font-weight: 600;
    color: var(--foreground);
  }

  p {
    margin: 4px 0 0;
    font-size: var(--app-text-md);
    line-height: 1.55;
    color: var(--muted-foreground);
  }
}

.env-section__head--row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.env-composer {
  margin-bottom: 12px;
  padding: 12px 14px;
  border: 1px dashed var(--border);
  border-radius: var(--radius);
  background: var(--muted);
}

.env-composer__sandbox {
  width: 100%;
  max-width: 280px;
  margin-bottom: 8px;
}

.env-section--aside {
  margin-top: 32px;
  padding-top: 24px;
  border-top: 1px solid var(--border);
}

.env-skill-list,
.env-sandbox-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.env-skill-card,
.env-sandbox-card {
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 14px 16px;
  background: var(--card);
}

.env-skill-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.env-skill-card__identity h4,
.env-sandbox-card h4 {
  margin: 0;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--foreground);
}

.env-skill-card__title {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.env-group__icon {
  flex-shrink: 0;
  color: var(--muted-foreground);
}

.env-group__desc {
  margin: 6px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.55;
  color: var(--muted-foreground);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.env-skill-card__sandbox {
  font-size: var(--app-text-sm);
  font-weight: 400;
  color: var(--muted-foreground);
}

.env-skill-card__status {
  flex-shrink: 0;
  font-size: var(--app-text-sm);
  line-height: 20px;
  padding: 0 8px;
  border-radius: var(--radius);
  background: color-mix(in srgb, var(--success) 12%, transparent);
  color: var(--success);

  &.is-needs {
    background: var(--muted);
    color: var(--muted-foreground);
  }
}

.env-secret-rows,
.env-sandbox-rows {
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0;
}

.env-kv {
  padding: 10px 0;
}

.env-kv + .env-kv {
  border-top: 1px solid var(--border);
}

.env-kv__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.env-kv__key {
  min-width: 0;
  flex: 1;

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: var(--app-text-md);
    color: var(--foreground);
    overflow-wrap: anywhere;
  }
}

.env-kv__actions {
  display: flex;
  align-items: center;
  flex-shrink: 0;
  margin: -4px -4px 0 0;
}

.env-kv__editor {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 8px;
}

.env-kv__editor > input {
  flex: 1;
  min-width: 0;
}

.env-secret__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: var(--app-text-md);
    color: var(--foreground);
    overflow-wrap: anywhere;
  }
}

.env-tag {
  font-size: var(--app-text-sm);
  line-height: 18px;
  padding: 0 8px;
  border-radius: var(--radius);
  background: var(--muted);
  color: var(--muted-foreground);
}

.env-tag--required {
  background: color-mix(in srgb, var(--warning) 12%, transparent);
  color: var(--warning);
}

.env-tag--user {
  background: color-mix(in srgb, var(--success) 12%, transparent);
  color: var(--success);
}

.env-tag--workspace {
  background: color-mix(in srgb, var(--primary) 10%, transparent);
  color: var(--primary);
}

.env-secret__desc,
.env-secret__when {
  margin: 4px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.5;
  color: var(--muted-foreground);
}

.env-secret__desc {
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.env-secret__when {
  color: var(--muted-foreground);
}

.env-new-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.env-new-row__value {
  flex: 1;
  min-width: 0;
}

.env-sandbox-card__empty {
  margin: 8px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.5;
  color: var(--muted-foreground);
}

.env-new-row__name {
  flex: 0 0 34%;
}

@media (max-width: 720px) {
  .env-kv__head {
    flex-wrap: wrap;
  }

  .env-new-row,
  .env-new-row__name {
    flex-wrap: wrap;
    flex-basis: 100%;
  }
}
</style>
