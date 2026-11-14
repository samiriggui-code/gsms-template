<template>
  <section class="flex flex-col gap-4" aria-labelledby="workspace-theme-title">
    <div class="flex flex-col gap-1">
      <h3 id="workspace-theme-title" class="text-base font-semibold text-foreground">{{ t('colorTheme.title') }}</h3>
      <p class="text-sm text-muted-foreground">{{ t('colorTheme.description') }}</p>
      <p v-if="!canEdit" class="text-sm text-muted-foreground">{{ t('colorTheme.adminOnly') }}</p>
    </div>

    <RadioGroup
      :model-value="activeId"
      :disabled="!canEdit || saving"
      class="grid grid-cols-2 gap-2 sm:gap-3 lg:grid-cols-4"
      :aria-label="t('colorTheme.title')"
      @update:model-value="(id) => chooseById(String(id))"
    >
      <Label
        v-for="item in cards"
        :key="item.id"
        :for="`workspace-theme-${item.id}`"
        class="flex cursor-pointer flex-col items-stretch gap-2 rounded-lg border bg-card p-2 font-normal text-card-foreground shadow-sm transition-colors hover:border-ring/60 has-[:focus-visible]:ring-[3px] has-[:focus-visible]:ring-ring/50 has-[[data-disabled]]:cursor-default"
        :class="item.id === activeId ? 'border-primary ring-2 ring-primary/30' : 'border-border'"
      >
        <RadioGroupItem :id="`workspace-theme-${item.id}`" :value="item.id" class="sr-only" />
        <ThemeSwatch :theme="item" :dark="isDark" />
        <span class="flex items-center justify-between gap-2 px-1 text-sm font-medium">
          <span class="truncate">{{ item.id === 'custom' ? item.name || t('colorTheme.custom') : item.name }}</span>
          <Check v-if="item.id === activeId" class="size-4 shrink-0 text-primary" aria-hidden="true" />
        </span>
      </Label>
    </RadioGroup>

    <div class="flex flex-wrap items-center gap-3">
      <Button v-if="canEdit" variant="outline" size="sm" :disabled="saving" @click="openImport">
        <Upload class="size-4" aria-hidden="true" />
        {{ t('colorTheme.import') }}
      </Button>
      <p class="text-xs text-muted-foreground">{{ t('colorTheme.askAssistant') }}</p>
    </div>

    <div v-if="canEditSite" class="flex flex-col gap-3 rounded-lg border bg-card p-4 text-card-foreground">
      <div class="flex flex-col gap-1">
        <span class="text-sm font-medium">{{ t('colorTheme.siteTitle') }}</span>
        <p class="text-sm text-muted-foreground">{{ t('colorTheme.siteDescription') }}</p>
      </div>
      <div class="flex flex-col gap-2.5">
        <div class="flex items-center gap-2">
          <Checkbox
            id="workspace-theme-site-landing"
            :model-value="site.landing"
            :disabled="saving"
            @update:model-value="(v) => toggleSite('landing', v === true)"
          />
          <Label for="workspace-theme-site-landing" class="font-normal">{{ t('colorTheme.siteLanding') }}</Label>
        </div>
        <div class="flex items-center gap-2">
          <Checkbox
            id="workspace-theme-site-docs"
            :model-value="site.docs"
            :disabled="saving"
            @update:model-value="(v) => toggleSite('docs', v === true)"
          />
          <Label for="workspace-theme-site-docs" class="font-normal">{{ t('colorTheme.siteDocs') }}</Label>
        </div>
      </div>
      <p class="text-xs text-muted-foreground">{{ t('colorTheme.siteHint') }}</p>
    </div>

    <Dialog v-model:open="importOpen">
      <DialogContent class="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{{ t('colorTheme.importTitle') }}</DialogTitle>
          <DialogDescription>
            {{ t('colorTheme.importDescription') }}
            <a href="https://tweakcn.com/editor/theme" target="_blank" rel="noopener noreferrer" class="font-medium text-primary underline-offset-4 hover:underline">tweakcn.com</a>
          </DialogDescription>
        </DialogHeader>
        <div class="flex flex-col gap-3">
          <Textarea
            v-model="importText"
            rows="9"
            class="max-h-72 font-mono text-xs"
            :placeholder="IMPORT_PLACEHOLDER"
            :aria-label="t('colorTheme.importTitle')"
          />
          <div class="flex flex-col gap-1.5">
            <Label for="workspace-theme-name">{{ t('colorTheme.importName') }}</Label>
            <Input id="workspace-theme-name" v-model="importName" maxlength="60" :placeholder="t('colorTheme.importNamePlaceholder')" />
          </div>
          <p v-if="importText.trim() && !parsed" class="text-sm text-destructive">{{ t('colorTheme.importInvalid') }}</p>
          <div v-if="parsedTheme" class="flex flex-col gap-1.5">
            <span class="text-sm font-medium">{{ t('colorTheme.importPreview') }}</span>
            <div class="grid grid-cols-2 gap-2">
              <ThemeSwatch :theme="parsedTheme" :dark="false" />
              <ThemeSwatch :theme="parsedTheme" :dark="true" />
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="ghost" @click="importOpen = false">{{ t('colorTheme.cancel') }}</Button>
          <Button :disabled="!parsedTheme || saving" @click="applyImported">{{ t('colorTheme.importApply') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Check, Upload } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import ThemeSwatch from './ThemeSwatch.vue'
import { updateWorkspaceTheme } from '@/api/uiTheme'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { COLOR_THEME_PRESETS, DEFAULT_COLOR_THEME_ID } from '@/theme/presets'
import { resolveWorkspaceTheme } from '@/theme/applyColorTheme'
import { parseTweakcnTheme } from '@/theme/parseTweakcn'
import { setWorkspaceTheme, workspaceTheme } from '@/theme/useWorkspaceTheme'
import type { ColorThemePreset, WorkspaceThemeConfig, WorkspaceThemeSite } from '@/theme/types'

const { t } = useI18n()
const IMPORT_PLACEHOLDER = ':root {\n  --background: …;\n  --primary: …;\n}\n.dark {\n  …\n}'
const authStore = useAuthStore()
const { isDark } = useTheme()

const canEdit = computed(() => authStore.hasRole('admin'))
const saving = ref(false)
/** Comme le thème : l'administrateur de l'espace choisit si la landing et la doc le suivent. */
const canEditSite = computed(() => canEdit.value)

const activeId = computed(() => resolveWorkspaceTheme(workspaceTheme.value).id)

/** Thèmes intégrés, plus le thème importé de l'espace s'il y en a un. */
const cards = computed<ColorThemePreset[]>(() => {
  const list = [...COLOR_THEME_PRESETS]
  if (activeId.value === 'custom') list.push(resolveWorkspaceTheme(workspaceTheme.value))
  return list
})

async function save(config: WorkspaceThemeConfig, name: string) {
  const previous = workspaceTheme.value
  saving.value = true
  setWorkspaceTheme(config) // appliqué tout de suite, annulé si le serveur refuse
  try {
    const res = await updateWorkspaceTheme(config)
    if (!res?.success) throw new Error('refused')
    setWorkspaceTheme(res.data ?? config)
    toast.success(t('colorTheme.applied', { name }))
    return true
  } catch {
    setWorkspaceTheme(previous)
    toast.error(t('colorTheme.applyFailed'))
    return false
  } finally {
    saving.value = false
  }
}

const site = computed<WorkspaceThemeSite>(() => ({
  landing: !!workspaceTheme.value?.site?.landing,
  docs: !!workspaceTheme.value?.site?.docs,
}))

async function toggleSite(page: keyof WorkspaceThemeSite, value: boolean) {
  if (!canEditSite.value || saving.value) return
  const current = workspaceTheme.value
  const next: WorkspaceThemeSite = { ...site.value, [page]: value }
  const config: WorkspaceThemeConfig = {
    preset_id: current?.preset_id || DEFAULT_COLOR_THEME_ID,
    custom: current?.preset_id === 'custom' ? current.custom : undefined,
    site: next,
  }
  saving.value = true
  try {
    const res = await updateWorkspaceTheme(config)
    if (!res?.success) throw new Error('refused')
    setWorkspaceTheme(res.data ?? config)
    toast.success(t(value ? 'colorTheme.siteOn' : 'colorTheme.siteOff', { page: t(page === 'landing' ? 'colorTheme.siteLanding' : 'colorTheme.siteDocs') }))
  } catch {
    toast.error(t('colorTheme.applyFailed'))
  } finally {
    saving.value = false
  }
}

function chooseById(id: string) {
  const item = cards.value.find((c) => c.id === id)
  if (item) choose(item)
}

function choose(item: ColorThemePreset) {
  if (!canEdit.value || saving.value || item.id === activeId.value) return
  if (item.id === 'custom') return
  void save({ preset_id: item.id }, item.name)
}

const importOpen = ref(false)
const importText = ref('')
const importName = ref('')
const parsed = computed(() => parseTweakcnTheme(importText.value))
const parsedTheme = computed<ColorThemePreset | null>(() =>
  parsed.value
    ? { id: 'custom', name: importName.value || parsed.value.name, theme: parsed.value.theme, light: parsed.value.light, dark: parsed.value.dark }
    : null,
)

function openImport() {
  importText.value = ''
  importName.value = ''
  importOpen.value = true
}

async function applyImported() {
  const theme = parsedTheme.value
  if (!theme) return
  const name = (importName.value || theme.name || t('colorTheme.custom')).trim().slice(0, 60)
  const ok = await save({ preset_id: 'custom', custom: { name, theme: theme.theme, light: theme.light, dark: theme.dark } }, name)
  if (ok) importOpen.value = false
}
</script>
