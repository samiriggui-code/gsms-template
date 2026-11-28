<template>
  <div class="gs-ui general-settings">
    <div class="section-header">
      <h2>{{ $t('general.title') }}</h2>
      <p class="section-description">{{ $t('general.description') }}</p>
    </div>

    <div class="settings-group">
      <!-- 语言选择 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ $t('language.language') }}</label>
          <p class="desc">{{ $t('language.languageDescription') }}</p>
        </div>
        <div class="setting-control">
          <Select :model-value="localLanguage" @update:model-value="(v) => { localLanguage = v as string; handleLanguageChange() }">
            <SelectTrigger class="w-[280px] max-w-full" :aria-label="$t('language.selectLanguage')">
              <SelectValue :placeholder="$t('language.selectLanguage')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="fr-FR">Français</SelectItem>
              <SelectItem value="en-US">{{ $t('language.enUS') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <!-- 主题设置 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ $t('theme.theme') }}</label>
          <p class="desc">{{ $t('theme.themeDescription') }}</p>
        </div>
        <div class="setting-control">
          <Select :model-value="localTheme" @update:model-value="(v) => { localTheme = v as ThemeMode; handleThemeChange(v as ThemeMode) }">
            <SelectTrigger class="w-[280px] max-w-full" :aria-label="$t('theme.selectTheme')">
              <SelectValue :placeholder="$t('theme.selectTheme')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="light">{{ $t('theme.light') }}</SelectItem>
              <SelectItem value="dark">{{ $t('theme.dark') }}</SelectItem>
              <SelectItem value="system">{{ $t('theme.system') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <!-- Thème de couleurs de l'espace (réglé par l'admin, appliqué à tous les membres) -->
      <div class="setting-row setting-row--block">
        <WorkspaceThemePicker class="w-full" />
      </div>

      <!-- Logo et icône de l'espace (réglés par l'admin) : remplacent ceux de GsKnora -->
      <div class="setting-row setting-row--block">
        <WorkspaceBrandPicker class="w-full" />
      </div>

      <!-- 界面字体 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ $t('font.uiFont') }}</label>
          <p class="desc">{{ $t('font.uiFontDescription') }}</p>
        </div>
        <div class="setting-control setting-control--stacked">
          <Select :model-value="localSansFont" @update:model-value="(v) => { localSansFont = v as FontKey; handleSansFontChange(v as FontKey) }">
            <SelectTrigger class="w-[280px] max-w-full" :aria-label="$t('font.selectFont')">
              <SelectValue :placeholder="$t('font.selectFont')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="opt in sansFontOptions" :key="opt.value" :value="opt.value">
                <span :style="{ fontFamily: opt.preview }">{{ opt.label }}</span>
              </SelectItem>
            </SelectContent>
          </Select>
          <div class="font-preview" :style="{ fontFamily: currentSansStack }">
            {{ $t('font.sansPreview') }}
          </div>
        </div>
      </div>

      <!-- 代码字体 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ $t('font.monoFont') }}</label>
          <p class="desc">{{ $t('font.monoFontDescription') }}</p>
        </div>
        <div class="setting-control setting-control--stacked">
          <Select :model-value="localMonoFont" @update:model-value="(v) => { localMonoFont = v as MonoFontKey; handleMonoFontChange(v as MonoFontKey) }">
            <SelectTrigger class="w-[280px] max-w-full" :aria-label="$t('font.selectFont')">
              <SelectValue :placeholder="$t('font.selectFont')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="opt in monoFontOptions" :key="opt.value" :value="opt.value">
                <span :style="{ fontFamily: opt.preview }">{{ opt.label }}</span>
              </SelectItem>
            </SelectContent>
          </Select>
          <div class="font-preview font-preview--mono" :style="{ fontFamily: currentMonoStack }">
            {{ $t('font.monoPreview') }}
          </div>
        </div>
      </div>

      <!-- 字体大小 -->
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ $t('font.fontSize') }}</label>
          <p class="desc">{{ $t('font.fontSizeDescription') }}</p>
        </div>
        <div class="setting-control">
          <ToggleGroup type="single" variant="outline" :model-value="localFontSize"
            :aria-label="$t('font.fontSize')"
            @update:model-value="(v) => { if (v) { localFontSize = v as typeof localFontSize; handleFontSizeChange(v as typeof localFontSize) } }">
            <ToggleGroupItem value="small" class="px-3">{{ $t('font.size.small') }}</ToggleGroupItem>
            <ToggleGroupItem value="normal" class="px-3">{{ $t('font.size.normal') }}</ToggleGroupItem>
            <ToggleGroupItem value="large" class="px-3">{{ $t('font.size.large') }}</ToggleGroupItem>
          </ToggleGroup>
        </div>
      </div>

      <HostApprovalDefaultSetting v-if="authStore.isLiteMode" />

      <!-- 自动下载更新开关 (Lite edition only) -->
      <div class="setting-row" v-if="authStore.isLiteMode">
        <div class="setting-info">
          <label>{{ $t('settings.autoCheckUpdate') }}</label>
          <p class="desc">{{ $t('settings.autoCheckUpdateDesc') }}</p>
        </div>
        <div class="setting-control">
          <Switch v-model="isAutoCheckUpdateEnabled" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Switch } from '@/components/ui/switch'
import WorkspaceThemePicker from '@/components/settings/WorkspaceThemePicker.vue'
import WorkspaceBrandPicker from '@/components/settings/WorkspaceBrandPicker.vue'
import { toast } from 'vue-sonner'
import { ref, onMounted, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { isSupportedLocale } from '@/i18n/resolveDefaultLocale'
import { useSettingsStore } from '@/stores/settings'
import { useAuthStore } from '@/stores/auth'
import { useTheme, type ThemeMode } from '@/composables/useTheme'
import HostApprovalDefaultSetting from './components/HostApprovalDefaultSetting.vue'
import {
  useFont,
  SANS_STACKS,
  MONO_STACKS,
  visibleSansKeys,
  visibleMonoKeys,
  type FontKey,
  type MonoFontKey,
  type FontSizeKey,
} from '@/composables/useFont'

const { t, locale } = useI18n()
const settingsStore = useSettingsStore()
const authStore = useAuthStore()
const { currentTheme, setTheme } = useTheme()
const {
  currentSans,
  currentMono,
  currentSize,
  setSansFont,
  setMonoFont,
  setFontSize,
} = useFont()

// 本地状态
const localLanguage = ref('fr-FR')
const localTheme = ref<ThemeMode>(currentTheme.value)
const localSansFont = ref<FontKey>(currentSans.value)
const localMonoFont = ref<MonoFontKey>(currentMono.value)
const localFontSize = ref<FontSizeKey>(currentSize.value)

// Keep the form in sync if preferences change externally (e.g. on user switch).
watch(currentTheme, (val) => { localTheme.value = val })
watch(currentSans, (val) => { localSansFont.value = val })
watch(currentMono, (val) => { localMonoFont.value = val })
watch(currentSize, (val) => { localFontSize.value = val })

const sansFontOptions = computed<{ value: FontKey; label: string; preview: string }[]>(() =>
  visibleSansKeys().map((key) => ({
    value: key,
    label: t(`font.sans.${key}`),
    preview: SANS_STACKS[key],
  })),
)

const monoFontOptions = computed<{ value: MonoFontKey; label: string; preview: string }[]>(() =>
  visibleMonoKeys().map((key) => ({
    value: key,
    label: t(`font.mono.${key}`),
    preview: MONO_STACKS[key],
  })),
)

// Live preview stacks, driven by the local form refs so the preview row
// updates immediately on selection — even before handleSansFontChange
// commits the choice to the global store and writes the CSS variable.
const currentSansStack = computed(() => SANS_STACKS[localSansFont.value] ?? SANS_STACKS.system)
const currentMonoStack = computed(() => MONO_STACKS[localMonoFont.value] ?? MONO_STACKS.system)

// 自动检查更新状态
const isAutoCheckUpdateEnabled = computed({
  get: () => settingsStore.isAutoCheckUpdateEnabled,
  set: (val) => {
    settingsStore.toggleAutoCheckUpdate(val)
    if (val) {
      // @ts-ignore
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.AutoCheckForUpdates) {
        // @ts-ignore
        window.go.main.App.AutoCheckForUpdates()
      }
    }
  }
})

// 初始化加载
onMounted(() => {
  // 从 localStorage 加载语言设置
  const savedLocale = localStorage.getItem('locale')
  if (savedLocale && isSupportedLocale(savedLocale)) {
    localLanguage.value = savedLocale
    locale.value = savedLocale
  } else {
    localLanguage.value = locale.value
  }
})

// 处理语言变化
const handleLanguageChange = () => {
  locale.value = localLanguage.value
  localStorage.setItem('locale', localLanguage.value)
  toast.success(t('language.languageSaved'))
    }

// 处理主题变化
const handleThemeChange = (val: ThemeMode) => {
  if (!setTheme(val)) {
    // Setter rejected the value (validation guard); roll the form back to
    // the canonical state so the UI doesn't drift.
    localTheme.value = currentTheme.value
    return
  }
}

// 处理字体变化
const handleSansFontChange = (val: FontKey) => {
  if (!setSansFont(val)) {
    localSansFont.value = currentSans.value
    return
  }
}

const handleMonoFontChange = (val: MonoFontKey) => {
  if (!setMonoFont(val)) {
    localMonoFont.value = currentMono.value
    return
  }
}

const handleFontSizeChange = (val: FontSizeKey) => {
  if (!setFontSize(val)) {
    localFontSize.value = currentSize.value
    return
  }
}
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.general-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.settings-group {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.setting-row {
  .setting-row();
}

// Le sélecteur de thème occupe toute la largeur (pas de colonne libellé / réglage).
.setting-row--block {
  display: block;
}

.setting-info {
  .setting-info();
}

.setting-control {
  .setting-control();
}

// When a font picker is rendered, stack the select on top of a live
// preview line so the user can verify their choice without hunting for
// an API Info page or a code block.
.setting-control--stacked {
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.font-preview {
  width: 280px;
  padding: 8px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--td-radius-medium);
  background: var(--td-bg-color-container);
  color: var(--td-text-color-primary);
  font-size: var(--app-text-base);
  line-height: 1.4;
  text-align: left;
  box-sizing: border-box;

  &--mono {
    // Harden the preview against wrap-around for long monospace samples.
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}
</style>
