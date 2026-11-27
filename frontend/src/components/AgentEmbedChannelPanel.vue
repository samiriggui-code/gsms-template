<template>
  <div class="embed-panel gs-ui">
    <div class="channels-section">
      <div class="channels-header">
        <span class="channels-title">{{ $t('embedPublish.channelsTitle') }}</span>
        <IntegrationsAgentFilter v-model="filterAgentId" :agents="agents" />
        <span class="channels-count">{{ channels.length }}</span>
      </div>

      <div class="channels-loading-wrap relative min-h-16">
        <div v-if="loading" class="absolute inset-0 z-[1] grid place-items-center"><Spinner /></div>
        <div v-if="!loading && channels.length === 0 && !authStore.hasRole('admin')" class="channels-empty">
          <Empty><EmptyDescription>{{ $t('embedPublish.empty') }}</EmptyDescription></Empty>
        </div>

        <div v-else-if="!loading" class="channel-grid">
          <!-- Cartes natives gardées : leur habillage vient de css/channel-panel-list.less, partagé avec IMChannelPanel. -->
          <button v-for="ch in channels" :key="ch.id" type="button" class="channel-card channel-card--clickable"
            @click="openDrawer(ch)">
            <div class="channel-card__badge">
              <AppIcon name="code" :size="22" />
            </div>
            <div class="channel-card__body">
              <div class="channel-card__header">
                <h3 class="channel-card__title">{{ channelDisplayName(ch) }}</h3>
                <Badge variant="warning" v-if="!ch.enabled">
                  {{ $t('embedPublish.disabled') }}
                </Badge>
              </div>
              <span v-if="agentDisplayName(ch)" class="channel-card__agent-name">
                {{ agentDisplayName(ch) }}
              </span>
            </div>
            <div v-if="authStore.hasRole('admin')" class="channel-card__actions" @click.stop>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button variant="ghost" size="icon-sm" @click.stop class="channel-card__action-btn channel-card__more"
                    :aria-label="$t('knowledgeBase.columnActions')"><AppIcon name="ellipsis" /></Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="gs-ui">
                  <DropdownMenuItem v-for="opt in channelMenuOptions(ch)" :key="opt.value"
                    @select="handleChannelMenuClick({ value: opt.value }, ch)">{{ opt.content }}</DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
              <GsConfirm :content="$t('embedPublish.deleteConfirm')" :confirm-text="$t('common.delete')" destructive @confirm="() => removeChannel(ch.id)">
                <GsTooltip :content="$t('common.delete')" side="top">
                  <Button variant="ghost" size="icon-sm" @click.stop class="channel-card__action-btn channel-card__delete text-destructive hover:text-destructive"><AppIcon name="delete" />
                    
                  </Button>
                </GsTooltip>
              </GsConfirm>
            </div>
          </button>

          <button v-if="authStore.hasRole('admin')" type="button" class="channel-card channel-card--add"
            @click="openCreate">
            <span class="channel-card__badge" aria-hidden="true">
              <AppIcon name="add" />
            </span>
            <div class="channel-card__body">
              <div class="channel-card__header">
                <span class="channel-card__title">{{ $t('embedPublish.create') }}</span>
              </div>
            </div>
            <span class="channel-card__actions channel-card__actions--spacer" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <SettingDrawer v-model:visible="showDrawer" class="embed-channel-drawer" :title="drawerTitle"
      :description="drawerStepDescription" icon="code" storage-key="setting-drawer:embed-channel" width="560px"
      :confirm-loading="saving" :confirm-text="drawerConfirmText" :hide-footer="!isAdmin" @confirm="handleDrawerConfirm"
      @cancel="closeDrawer">
      <template v-if="wizardStep > 0" #footer-left>
        <Button variant="outline" @click="prevWizardStep">
          {{ $t('datasource.back') }}
        </Button>
      </template>

      <div class="im-steps">
        <Button v-for="(title, i) in stepTitles" :key="i" variant="ghost"
          class="h-auto min-w-0 flex-1 justify-start gap-1.5 p-0 text-[13px] font-normal hover:bg-transparent dark:hover:bg-transparent"
          :class="['im-step', { active: wizardStep === i, done: wizardStep > i }]"
          :aria-current="wizardStep === i ? 'step' : undefined" @click="goToWizardStep(i)">
          <span class="im-step-num">
            <AppIcon v-if="wizardStep > i" name="check" class="im-step-check" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="im-step-title">{{ title }}</span>
        </Button>
      </div>

      <!-- Step 1: Channel -->
      <div v-if="wizardStep === 0" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionChannel') }}</h4>

          <div class="form-item">
            <label class="form-label required">{{ $t('integrations.boundAgent') }}</label>
            <div class="agent-field-row">
              <GsSearchSelect v-model="createAgentId" :options="agentOptions" :placeholder="$t('integrations.selectAgentPlaceholder')" />
            </div>
          </div>

          <div v-if="editingId && isAdmin" class="setting-row setting-row--last">
            <div class="setting-info">
              <label>{{ $t('embedPublish.enabled') }}</label>
            </div>
            <div class="setting-control">
              <Switch v-model="editingEnabled" />
            </div>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.name') }}</label>
            <Input v-model="form.name" :disabled="!isAdmin" :placeholder="$t('embedPublish.namePlaceholder')" @focus="channelNameTouched = true" />
            <p v-if="!editingId" class="form-desc">{{ $t('embedPublish.nameDefaultHint') }}</p>
            <p v-else class="form-desc">{{ $t('embedPublish.nameDesc') }}</p>
          </div>

        </section>
      </div>

      <!-- Step 2: Security -->
      <div v-else-if="wizardStep === 1" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionSecurity') }}</h4>

          <div v-if="canUseSitePlacements" class="form-item">
            <label class="form-label">{{ $t('embedPublish.originType') }}</label>
            <GsSelect v-model="originType" :disabled="!isAdmin"
              :options="[{ value: 'external', label: $t('embedPublish.originTypeExternal') },
                { value: 'internal', label: $t('embedPublish.originTypeInternal') }]" />
            <p class="form-desc">{{ $t('embedPublish.originTypeHint') }}</p>
          </div>

          <div v-if="isInternalOrigin" class="form-item">
            <label class="form-label">{{ $t('embedPublish.sitePlacements') }}</label>
            <GsMultiSelect v-model="sitePlacements" :disabled="!isAdmin"
              :class="{ 'ring-1 ring-destructive rounded-md': !!sitePlacementsError }"
              :options="[{ value: 'homepage', label: $t('embedPublish.sitePlacementHomepage') },
                { value: 'docs', label: $t('embedPublish.sitePlacementDocs') }]"
              @update:model-value="sitePlacementsError = ''" />
            <p v-if="sitePlacementsError" class="form-desc form-desc--error">{{ sitePlacementsError }}</p>
            <p v-else class="form-desc">{{ $t('embedPublish.sitePlacementsHint', { origin: siteOrigin }) }}</p>
          </div>

          <div v-else class="form-item">
            <label class="form-label">{{ $t('embedPublish.allowedOrigins') }}</label>
            <Textarea v-model="originsText" :disabled="!isAdmin" :placeholder="$t('embedPublish.originsPlaceholder')"
              :aria-invalid="originsError ? true : undefined" rows="2" class="max-h-[104px]"
              @update:model-value="originsError = ''" />
            <p v-if="originsError" class="form-desc form-desc--error">{{ originsError }}</p>
            <p v-else class="form-desc">{{ $t('embedPublish.originsHint') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.rateLimitLabel') }}</label>
            <NumberField v-model="form.rate_limit_per_minute" :disabled="!isAdmin" :min="1" :max="600" class="form-number w-[160px]"><NumberFieldContent><NumberFieldDecrement /><NumberFieldInput /><NumberFieldIncrement /></NumberFieldContent></NumberField>
            <p class="form-desc">{{ $t('embedPublish.rateLimitDesc') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.rateLimitDayLabel') }}</label>
            <NumberField v-model="form.rate_limit_per_day" :disabled="!isAdmin" :min="1" :max="1000000" class="form-number w-[160px]"><NumberFieldContent><NumberFieldDecrement /><NumberFieldInput /><NumberFieldIncrement /></NumberFieldContent></NumberField>
            <p class="form-desc">{{ $t('embedPublish.rateLimitDayDesc') }}</p>
          </div>
        </section>
      </div>

      <!-- Step 3: Capabilities -->
      <div v-else-if="wizardStep === 2" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionCapabilities') }}</h4>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.welcomeMessage') }}</label>
            <Textarea v-model="form.welcome_message" :disabled="!isAdmin" :placeholder="$t('embedPublish.welcomePlaceholder')" rows="2" class="max-h-[104px]" />
            <p class="form-desc">{{ $t('embedPublish.welcomeMessageDesc') }}</p>
          </div>

          <div class="settings-group">
            <div class="setting-row">
              <div class="setting-info">
                <label>{{ $t('embedPublish.showSuggestedQuestions') }}</label>
                <p class="desc">{{ $t('embedPublish.showSuggestedQuestionsDesc') }}</p>
              </div>
              <div class="setting-control">
                <Switch v-model="form.show_suggested_questions" :disabled="!isAdmin" />
              </div>
            </div>

            <div class="setting-row">
              <div class="setting-info">
                <label>{{ $t('embedPublish.allowWebSearch') }}</label>
                <p class="desc">{{ $t('embedPublish.allowWebSearchDesc') }}</p>
                <p v-if="form.allow_web_search && !agentWebSearchEnabledEffective" class="desc desc--warn">
                  {{ $t('embedPublish.agentWebSearchDisabledHint') }}
                </p>
              </div>
              <div class="setting-control">
                <Switch v-model="form.allow_web_search" :disabled="!isAdmin" />
              </div>
            </div>

            <div class="setting-row">
              <div class="setting-info">
                <label>{{ $t('embedPublish.allowFileUpload') }}</label>
                <p class="desc">{{ $t('embedPublish.allowFileUploadDesc') }}</p>
                <p v-if="form.allow_file_upload && !agentImageUploadEnabledEffective" class="desc desc--warn">
                  {{ $t('embedPublish.agentImageUploadDisabledHint') }}
                </p>
              </div>
              <div class="setting-control">
                <Switch v-model="form.allow_file_upload" :disabled="!isAdmin" />
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- Step 4: Appearance -->
      <div v-else-if="wizardStep === 3" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionAppearance') }}</h4>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.pageTitle') }}</label>
            <Input v-model="form.page_title" :disabled="!isAdmin" :placeholder="$t('embedPublish.pageTitlePlaceholder')" />
            <p class="form-desc">{{ $t('embedPublish.pageTitleDesc') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.avatar') }}</label>
            <div class="embed-avatar-choices" role="radiogroup" :aria-label="$t('embedPublish.avatar')">
              <button type="button" role="radio" :aria-checked="!agentAvatar" :disabled="!isAdmin"
                class="embed-avatar-choice" :class="{ 'is-selected': !agentAvatar }" @click="agentAvatar = ''">
                <AppIcon name="chat" />
              </button>
              <button v-for="path in AGENT_AVATAR_LIBRARY" :key="path" type="button" role="radio"
                :aria-checked="agentAvatar === path" :disabled="!isAdmin" class="embed-avatar-choice"
                :class="{ 'is-selected': agentAvatar === path }" @click="agentAvatar = path">
                <img :src="path" alt="" class="embed-avatar-photo" />
              </button>
            </div>
            <p class="form-desc">{{ $t('embedPublish.avatarDesc') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.headerTitleMode') }}</label>
            <GsSelect v-model="form.header_title_mode" :disabled="!isAdmin" :options="headerTitleModeOptions" />
            <p class="form-desc">{{ $t('embedPublish.headerTitleModeDesc') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.widgetPosition') }}</label>
            <GsSelect v-model="form.widget_position" :disabled="!isAdmin" :options="positionOptions" />
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.defaultLocale') }}</label>
            <GsSelect v-model="form.default_locale" :disabled="!isAdmin" :options="defaultLocaleOptions" />
            <p class="form-desc">{{ $t('embedPublish.defaultLocaleDesc') }}</p>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.primaryColor') }}</label>
            <!-- Empty colour = the bubble follows the workspace colour theme. -->
            <label class="flex items-center gap-2 text-sm">
              <Switch :model-value="!form.primary_color" :disabled="!isAdmin" @update:model-value="setFollowTheme" />
              {{ $t('embedPublish.followTheme') }}
            </label>
            <p class="form-desc">{{ $t('embedPublish.followThemeDesc') }}</p>
            <div v-if="form.primary_color" class="flex items-center gap-2">
              <!-- Sélecteur de couleur natif gardé : pas d'équivalent shadcn. -->
              <input v-model="form.primary_color" type="color" :disabled="!isAdmin"
                class="h-9 w-12 cursor-pointer rounded-md border border-input bg-transparent p-1 disabled:cursor-not-allowed"
                :aria-label="$t('embedPublish.primaryColor')" />
              <Input v-model="form.primary_color" :disabled="!isAdmin" class="w-[120px] font-mono" maxlength="7"
                :aria-label="$t('embedPublish.primaryColor')" />
            </div>
          </div>

          <div class="form-item">
            <label class="form-label">{{ $t('embedPublish.widgetPreview') }}</label>
            <div class="widget-preview" :class="`pos-${form.widget_position}`">
              <div class="preview-surface">
                <!-- Aperçu décoratif du lanceur : simple pastille, pas un contrôle. -->
                <span class="preview-launcher"
                  :style="{ background: form.primary_color || defaultPrimaryColor }" aria-hidden="true">
                  <img v-if="agentAvatar" :src="agentAvatar" alt="" class="embed-avatar-photo" />
                  <AppIcon v-else name="chat" />
                </span>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- Step 5: Webhook -->
      <div v-else-if="wizardStep === 4" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionWebhook') }}</h4>

          <div class="settings-group">
            <div class="settings-group__field">
              <label class="form-label">{{ $t('embedPublish.webhookUrl') }}</label>
              <Input v-model="form.webhook_url" :disabled="!isAdmin" autocomplete="off" :placeholder="$t('embedPublish.webhookUrlPlaceholder')" />
              <p class="form-desc">{{ $t('embedPublish.webhookUrlDesc') }}</p>
            </div>

            <div class="settings-group__field">
              <label class="form-label">{{ $t('embedPublish.webhookSecret') }}</label>
              <Input v-model="form.webhook_secret" :disabled="!isAdmin" type="password" autocomplete="new-password" :placeholder="webhookSecretPlaceholder" />
              <p class="form-desc">{{ $t('embedPublish.webhookSecretDesc') }}</p>
            </div>
          </div>
        </section>

        <div v-if="!editingId" class="deploy-hint" role="note">
          <AppIcon name="info-circle" class="deploy-hint__icon" />
          <p>{{ $t('embedPublish.deployAfterSaveHint') }}</p>
        </div>
      </div>

      <!-- Step 6: Deploy (edit only) -->
      <div v-else-if="editingId" class="im-step-body">
        <section class="setting-drawer__section embed-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('embedPublish.sectionDeploy') }}</h4>
          <p v-if="isInternalOrigin" class="snippet-note snippet-note--ok">{{ $t('embedPublish.deployInternalReady') }}</p>
          <p v-else class="form-desc form-desc--block">{{ $t('embedPublish.deployIntro') }}</p>

          <div v-if="!isInternalOrigin" class="deploy-block">
            <h5 class="deploy-block__title">{{ $t('embedPublish.deployStepEmbed') }}</h5>
            <p class="deploy-block__desc">{{ $t('embedPublish.deployStepEmbedDesc') }}</p>

            <Tabs v-model="drawerSnippetTab" class="snippet-tabs">
              <TabsList class="h-auto flex-wrap">
                <TabsTrigger value="iframe">{{ $t('embedPublish.tabIframe') }}</TabsTrigger>
                <TabsTrigger value="widget">{{ $t('embedPublish.tabWidget') }}</TabsTrigger>
                <TabsTrigger value="secure">{{ $t('embedPublish.tabSecure') }}</TabsTrigger>
              </TabsList>
            </Tabs>
            <p class="snippet-scenario">{{ snippetScenarioHint }}</p>
            <p v-if="drawerSnippetTab === 'widget'" class="snippet-note">
              {{ $t('embedPublish.widgetTokenNote') }}
            </p>
            <p v-else-if="drawerSnippetTab === 'secure'" class="snippet-note snippet-note--ok">
              {{ $t('embedPublish.secureTokenNote') }}
            </p>

            <div v-if="drawerSnippetTab !== 'secure'" class="embed-token-warning" role="note">
              <AppIcon name="error-circle" class="embed-token-warning__icon" />
              <p>{{ $t('embedPublish.publishTokenWarning') }}</p>
            </div>

            <div class="code-panel">
              <div class="code-panel__toolbar">
                <span class="code-panel__label">
                  {{ drawerSnippetTab === 'iframe' ? $t('embedPublish.embedCode') : $t('embedPublish.widgetCode') }}
                </span>
                <div class="code-panel__actions">
                  <Button variant="ghost" size="sm" :disabled="previewLoading" v-if="drawerSnippetTab !== 'secure'" @click="openPreviewFromDrawer"><Spinner v-if="previewLoading" /><AppIcon v-else name="browse" />
                    
                    {{ $t('embedPublish.preview') }}
                  </Button>
                  <Button variant="outline" size="sm" @click="copyDrawerSnippet"><AppIcon name="file-copy" />
                    
                    {{ $t('embedPublish.copyCode') }}
                  </Button>
                </div>
              </div>
              <pre class="code-panel__pre">{{ drawerSnippet }}</pre>
            </div>

            <template v-if="drawerSnippetTab === 'secure'">
              <p class="snippet-scenario">{{ $t('embedPublish.secureServerLabel') }}</p>
              <Tabs v-model="secureServerLangTab" class="snippet-tabs server-lang-tabs">
                <TabsList>
                  <TabsTrigger value="node">{{ $t('embedPublish.tabServerNode') }}</TabsTrigger>
                  <TabsTrigger value="go">{{ $t('embedPublish.tabServerGo') }}</TabsTrigger>
                </TabsList>
              </Tabs>
              <div class="code-panel">
                <div class="code-panel__toolbar">
                  <span class="code-panel__label">{{ secureServerCodeLabel }}</span>
                  <div class="code-panel__actions">
                    <Button variant="outline" size="sm" @click="copySecureServerExample"><AppIcon name="file-copy" />
                      
                      {{ $t('embedPublish.copyCode') }}
                    </Button>
                  </div>
                </div>
                <pre class="code-panel__pre">{{ secureServerExample }}</pre>
              </div>
            </template>
          </div>

          <div v-if="!isInternalOrigin" class="deploy-block">
            <h5 class="deploy-block__title">{{ $t('embedPublish.channelKey') }}</h5>
            <p class="deploy-block__desc">{{ $t('embedPublish.channelKeyDesc') }}</p>

            <div v-if="drawerChannel" class="channel-key-control">
              <Input :model-value="displayChannelKey(editingId)" readonly type="text" class="mono-text-input channel-key-input" :placeholder="tokenFor(drawerChannel) ? '' : $t('embedPublish.channelKeyUnavailable')" />
              <template v-if="tokenFor(drawerChannel)">
                <Button variant="ghost" size="sm" :title="revealedTokens[editingId] ? $t('embedPublish.hideKey') : $t('embedPublish.revealKey')" @click="toggleReveal(editingId)">
                  <AppIcon :name="revealedTokens[editingId] ? 'browse-off' : 'browse'" />
                </Button>
                <Button variant="ghost" size="sm" :title="$t('embedPublish.copyChannelKeyTitle')" @click="copyToken(drawerChannel)">
                  <AppIcon name="file-copy" />
                </Button>
              </template>
              <GsConfirm v-if="isAdmin" :content="$t('embedPublish.resetKeyConfirmBody')" :confirm-text="$t('embedPublish.resetKeyConfirmOk')" destructive @confirm="performRotate(editingId)">
                <Button variant="ghost" size="sm" :disabled="rotating" :title="$t('embedPublish.resetKeyTitle')" class="text-destructive hover:text-destructive"><Spinner v-if="rotating" />
                  <AppIcon name="refresh" />
                </Button>
              </GsConfirm>
            </div>
            <p v-if="drawerChannel && !tokenFor(drawerChannel)" class="form-desc">
              {{ $t('embedPublish.channelKeyHint') }}
            </p>
          </div>

        </section>
      </div>
    </SettingDrawer>

    <EmbedChannelPreview v-model:visible="previewVisible" :channel-id="previewChannel?.id || ''" :token="previewToken"
      :mode="previewMode" :title="previewChannel?.name || $t('embedPublish.preview')"
      :primary-color="previewChannel?.primary_color" :position="previewPosition" :refresh-key="previewNonce"
      :locale="previewLocale" />
  </div>
</template>

<script setup lang="ts">
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import GsMultiSelect from '@/components/gs/GsMultiSelect.vue'
import { NumberField, NumberFieldContent, NumberFieldDecrement, NumberFieldIncrement, NumberFieldInput } from '@/components/ui/number-field'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { copyWithToast } from '@/utils/clipboard'
import { useAuthStore } from '@/stores/auth'
import { docsBaseUrl } from '@/utils/runtimeConfig'
import SettingDrawer from '@/components/settings/SettingDrawer.vue'
import EmbedChannelPreview from '@/components/EmbedChannelPreview.vue'
import {
  listAllEmbedChannels,
  createEmbedChannel,
  getEmbedChannel,
  updateEmbedChannel,
  deleteEmbedChannel,
  rotateEmbedToken,
  issueEmbedPreviewSession,
  buildEmbedSnippet,
  buildWidgetSnippet,
  buildSecureWidgetSnippet,
  buildSecureServerNodeExample,
  buildSecureServerGoExample,
  getEmbedChannelStats,
  clearEmbedStoredChatSession,
  clearEmbedStoredChatSessionIfAgentMismatch,
  type EmbedChannel,
  type EmbedLocaleTag,
  type HeaderTitleMode,
  type WidgetPosition,
} from '@/api/embed'
import {
  parseAllowedOrigins,
  validateAllowedOrigins,
  type AllowedOriginsValidationError,
} from '@/utils/embedAllowedOrigins'
import { getAgentById, updateAgent, type CustomAgent } from '@/api/agent'
import { AGENT_AVATAR_LIBRARY } from '@/utils/agentAvatars'
import { useChatResourcesStore } from '@/stores/chatResources'
import IntegrationsAgentFilter from '@/components/IntegrationsAgentFilter.vue'

const filterAgentId = defineModel<string>('filterAgentId', { default: '' })

const { t } = useI18n()
const authStore = useAuthStore()
const chatResources = useChatResourcesStore()
const isAdmin = computed(() => authStore.hasRole('admin'))

const loading = ref(false)
const saving = ref(false)
const allChannels = ref<EmbedChannel[]>([])
const channels = computed(() => {
  const filter = filterAgentId.value?.trim()
  if (!filter) return allChannels.value
  return allChannels.value.filter((ch) => ch.agent_id === filter)
})
const revealedTokens = reactive<Record<string, boolean>>({})
const previewVisible = ref(false)
const previewChannel = ref<EmbedChannel | null>(null)
const previewToken = ref('')
const previewMode = ref<'iframe' | 'widget'>('iframe')
const previewLoading = ref(false)
const previewNonce = ref(0)
const previewLocale = ref('')
const rotating = ref(false)
const showDrawer = ref(false)
const editingId = ref('')
const editingEnabled = ref(true)
const wizardStep = ref(0)
const originsText = ref('')
const originsError = ref('')
// "internal" means a page of the site shipped with GsKnora: no snippet, no token to paste.
const originType = ref<'external' | 'internal'>('external')
const sitePlacements = ref<string[]>([])
const sitePlacementsError = ref('')
const canUseSitePlacements = computed(() => authStore.isSystemAdmin)
const isInternalOrigin = computed(() => canUseSitePlacements.value && originType.value === 'internal')
const siteOrigin = computed(() => new URL(docsBaseUrl()).origin)
const drawerSnippetTab = ref<'iframe' | 'widget' | 'secure'>('iframe')
const secureServerLangTab = ref<'node' | 'go'>('node')
const sessionStats = ref<Record<string, number>>({})
const agents = ref<CustomAgent[]>([])
const createAgentId = ref('')
const channelNameTouched = ref(false)

const agentOptions = computed(() =>
  agents.value.map((agent) => ({ label: agent.name, value: agent.id })),
)

const drawerAgentId = computed(() => {
  if (editingId.value) {
    return drawerChannel.value?.agent_id || ''
  }
  return createAgentId.value
})

const drawerAgent = computed(() =>
  agents.value.find((agent) => agent.id === drawerAgentId.value),
)

// Avatar de l'agent relié au canal, choisi à l'étape Apparence ; enregistré sur l'agent avec le canal.
const agentAvatar = ref('')
watch(drawerAgent, (agent) => { agentAvatar.value = agent?.avatar || '' }, { immediate: true })

async function saveAgentAvatar(agentId: string) {
  const current = agents.value.find((agent) => agent.id === agentId)
  if (!agentId || (current?.avatar || '') === agentAvatar.value) return
  // La mise à jour d'un agent remplace sa configuration : on repart de l'agent complet.
  const full = (await getAgentById(agentId))?.data
  if (!full) return
  await updateAgent(agentId, { name: full.name, description: full.description, avatar: agentAvatar.value, config: full.config })
  if (current) current.avatar = agentAvatar.value
}

const agentWebSearchEnabledEffective = computed(() =>
  drawerAgent.value?.config?.web_search_enabled === true,
)

const agentImageUploadEnabledEffective = computed(() =>
  drawerAgent.value?.config?.image_upload_enabled === true,
)

// Primary colour of the default theme (« claude »), used before the theme is applied.
const WEKNORA_BRAND_COLOR = '#c96442'

function getDefaultEmbedPrimaryColor(): string {
  if (typeof window === 'undefined') return WEKNORA_BRAND_COLOR
  const css = getComputedStyle(document.documentElement).getPropertyValue('--td-brand-color').trim()
  return css || WEKNORA_BRAND_COLOR
}

const defaultPrimaryColor = getDefaultEmbedPrimaryColor()

// Switching "follow the theme" off starts from the theme's current colour.
function setFollowTheme(follow: boolean | 'indeterminate') {
  form.value.primary_color = follow === true ? '' : getDefaultEmbedPrimaryColor()
}

const defaultForm = () => ({
  name: '',
  welcome_message: '',
  rate_limit_per_minute: 30,
  rate_limit_per_day: 10000,
  primary_color: '',
  page_title: '',
  header_title_mode: 'channel' as HeaderTitleMode,
  show_suggested_questions: true,
  widget_position: 'bottom-right' as WidgetPosition,
  allow_web_search: false,
  allow_file_upload: false,
  default_locale: '' as EmbedLocaleTag,
  webhook_url: '',
  webhook_secret: '',
})
const form = ref(defaultForm())
const webhookSecretPlaceholder = computed(() =>
  drawerChannel.value?.has_webhook_secret
    ? t('embedPublish.webhookSecretKeep')
    : t('embedPublish.webhookSecretPlaceholder'))

const positionOptions = computed(() => ([
  { label: t('embedPublish.positionBottomRight'), value: 'bottom-right' },
  { label: t('embedPublish.positionBottomLeft'), value: 'bottom-left' },
  { label: t('embedPublish.positionTopRight'), value: 'top-right' },
  { label: t('embedPublish.positionTopLeft'), value: 'top-left' },
]))

const headerTitleModeOptions = computed(() => ([
  { label: t('embedPublish.headerTitleModeChannel'), value: 'channel' },
  { label: t('embedPublish.headerTitleModeSession'), value: 'session' },
]))

const defaultLocaleOptions = computed(() => ([
  { label: t('embedPublish.defaultLocaleBrowser'), value: '' },
  { label: 'Français', value: 'fr-FR' },
  { label: 'English', value: 'en-US' },
]))

const channelMenuOptions = (ch: EmbedChannel) => {
  const items: Array<{ content: string; value: string }> = []
  if (isAdmin.value) {
    items.push({ content: t('embedPublish.preview'), value: 'preview' })
  }
  items.push({
    content: ch.enabled ? t('common.off') : t('common.on'),
    value: 'toggle',
  })
  return items
}

function handleChannelMenuClick(data: { value?: string }, ch: EmbedChannel) {
  if (data.value === 'preview') {
    void openPreviewForChannel(ch)
    return
  }
  if (data.value === 'toggle') {
    void toggleEnabled(ch, !ch.enabled)
  }
}

const drawerTitle = computed(() => {
  if (!editingId.value) return t('embedPublish.createTitle')
  const ch = drawerChannel.value
  const agentId = createAgentId.value || ch?.agent_id || ''
  return channelDisplayName({
    id: editingId.value,
    name: form.value.name,
    agent_id: agentId,
  } as EmbedChannel)
})

function defaultEmbedChannelName(agentId = createAgentId.value): string {
  const agent = agentId ? agents.value.find((item) => item.id === agentId) : undefined
  if (agent?.name?.trim()) {
    return t('embedPublish.defaultChannelNameWithAgent', { agent: agent.name.trim() })
  }
  return t('embedPublish.defaultChannelName')
}

function resolvedEmbedChannelName(): string {
  return form.value.name.trim() || defaultEmbedChannelName()
}

function channelDisplayName(ch: EmbedChannel): string {
  if (ch.name?.trim()) return ch.name.trim()
  return defaultEmbedChannelName(ch.agent_id)
}

function applyDefaultChannelNameIfNeeded() {
  if (!editingId.value && !channelNameTouched.value) {
    form.value.name = defaultEmbedChannelName()
  }
}

const stepTitles = computed(() => {
  const steps = [
    t('embedPublish.stepChannel'),
    t('embedPublish.stepSecurity'),
    t('embedPublish.stepCapabilities'),
    t('embedPublish.stepAppearance'),
    t('embedPublish.stepWebhook'),
  ]
  if (editingId.value) steps.push(t('embedPublish.stepDeploy'))
  return steps
})

const drawerStepDescription = computed(() => stepTitles.value[wizardStep.value] ?? '')

const drawerConfirmText = computed(() =>
  wizardStep.value < stepTitles.value.length - 1 ? t('common.next') : t('common.save'),
)

function validateWizardStep(step: number): boolean {
  if (step === 0 && !createAgentId.value) {
    toast.warning(t('integrations.selectAgentHint'))
    return false
  }
  if (step === 1) {
    if (!validateSitePlacements()) return false
    const originsValidation = validateAllowedOrigins(effectiveOrigins())
    if (!originsValidation.ok) {
      originsError.value = originsValidationMessage(originsValidation.error)
      toast.warning(originsError.value)
      return false
    }
    originsError.value = ''
  }
  return true
}

function prevWizardStep() {
  if (wizardStep.value > 0) wizardStep.value -= 1
}

function goToWizardStep(step: number) {
  if (step < 0 || step >= stepTitles.value.length) return
  wizardStep.value = step
}

function goToDeployStep() {
  if (!editingId.value) return
  wizardStep.value = stepTitles.value.length - 1
}

async function handleDrawerConfirm() {
  if (wizardStep.value < stepTitles.value.length - 1) {
    if (!validateWizardStep(wizardStep.value)) return
    wizardStep.value += 1
    return
  }
  await saveForm()
}

const drawerChannel = computed(() =>
  editingId.value ? channels.value.find((ch) => ch.id === editingId.value) : null)

const previewPosition = computed((): WidgetPosition =>
  (previewChannel.value?.widget_position as WidgetPosition) || 'bottom-right')

function agentDisplayName(ch: EmbedChannel): string {
  return agentForChannel(ch)?.name || ''
}

function agentForChannel(ch: EmbedChannel): CustomAgent | undefined {
  return agents.value.find((agent) => agent.id === ch.agent_id)
}

function mergeChannelDetail(detail: EmbedChannel) {
  const idx = allChannels.value.findIndex((ch) => ch.id === detail.id)
  if (idx >= 0) {
    allChannels.value[idx] = { ...allChannels.value[idx], ...detail }
  }
}

const load = async () => {
  loading.value = true
  try {
    const [res] = await Promise.all([
      listAllEmbedChannels(),
      chatResources.ensureAgents(),
    ])
    allChannels.value = res?.data || []
    agents.value = chatResources.agents as CustomAgent[]
    await Promise.all(allChannels.value.map(async (ch) => {
      try {
        const statsRes = await getEmbedChannelStats(ch.id)
        if (statsRes?.data?.session_count != null) {
          sessionStats.value = { ...sessionStats.value, [ch.id]: statsRes.data.session_count }
        }
      } catch {
        // Stats are best-effort for the channel list subtitle.
      }
    }))
  } finally {
    loading.value = false
  }
}

watch(filterAgentId, (id) => {
  if (!showDrawer.value && !editingId.value && id) {
    createAgentId.value = id
  }
})

onMounted(() => {
  void load()
})

watch(stepTitles, (titles) => {
  if (wizardStep.value >= titles.length) {
    wizardStep.value = Math.max(0, titles.length - 1)
  }
})

watch([createAgentId, () => agents.value.length], () => {
  applyDefaultChannelNameIfNeeded()
})

watch(createAgentId, (agentId, prev) => {
  if (!editingId.value || !agentId || agentId === prev || !previewVisible.value) return
  const ch = drawerChannel.value
  if (!ch) return
  clearEmbedStoredChatSessionIfAgentMismatch(ch.id, agentId)
  previewNonce.value += 1
})

const tokenFor = (ch: EmbedChannel) => ch.publish_token || ''

const displayChannelKey = (channelId: string) => {
  const ch = channels.value.find((c) => c.id === channelId)
  const token = ch ? tokenFor(ch) : ''
  if (!token) return ''
  if (revealedTokens[channelId]) return token
  let masked = ''
  for (let i = 0; i < token.length; i++) masked += '•'
  return masked
}

const toggleReveal = (channelId: string) => {
  revealedTokens[channelId] = !revealedTokens[channelId]
}

const copyToken = async (ch: EmbedChannel) => {
  const token = tokenFor(ch)
  if (!token) {
    toast.warning(t('embedPublish.tokenHint'))
    return
  }
  await copyWithToast(token, 'embedPublish.tokenCopied')
}

const iframeSnippet = (ch: EmbedChannel) => {
  const token = tokenFor(ch)
  // The bare iframe has no host to hand off a token, so it must embed the
  // publish token in the URL; without a token the snippet cannot work.
  if (!token) return `<!-- ${t('embedPublish.tokenHint')} -->`
  return buildEmbedSnippet(ch.id, token)
}

const widgetSnippet = (ch: EmbedChannel) => {
  const token = tokenFor(ch)
  if (!token) return `<!-- ${t('embedPublish.tokenHint')} -->`
  const position = (ch.widget_position as WidgetPosition) || 'bottom-right'
  return buildWidgetSnippet(ch.id, token, {
    primaryColor: ch.primary_color || getDefaultEmbedPrimaryColor(),
    title: ch.page_title || ch.name,
    position,
  })
}

const secureSnippet = (ch: EmbedChannel) => {
  const position = (ch.widget_position as WidgetPosition) || 'bottom-right'
  return buildSecureWidgetSnippet(ch.id, {
    primaryColor: ch.primary_color || getDefaultEmbedPrimaryColor(),
    title: ch.page_title || ch.name,
    position,
  })
}

const secureServerExample = computed(() => {
  const ch = drawerChannel.value
  if (!ch) return ''
  return secureServerLangTab.value === 'go'
    ? buildSecureServerGoExample(ch.id)
    : buildSecureServerNodeExample(ch.id)
})

const secureServerCodeLabel = computed(() =>
  secureServerLangTab.value === 'go'
    ? t('embedPublish.tabServerGo')
    : t('embedPublish.tabServerNode'),
)

const drawerSnippet = computed(() => {
  const ch = drawerChannel.value
  if (!ch) return ''
  if (drawerSnippetTab.value === 'secure') return secureSnippet(ch)
  return drawerSnippetTab.value === 'widget' ? widgetSnippet(ch) : iframeSnippet(ch)
})

const snippetScenarioHint = computed(() => {
  if (drawerSnippetTab.value === 'secure') return t('embedPublish.embedSecureDesc')
  return drawerSnippetTab.value === 'widget'
    ? t('embedPublish.embedWidgetDesc')
    : t('embedPublish.embedIframeDesc')
})

const fillFormFromChannel = (ch: EmbedChannel) => {
  editingId.value = ch.id
  editingEnabled.value = ch.enabled
  createAgentId.value = ch.agent_id
  form.value = {
    name: ch.name,
    welcome_message: ch.welcome_message,
    rate_limit_per_minute: ch.rate_limit_per_minute || 30,
    rate_limit_per_day: ch.rate_limit_per_day || 10000,
    primary_color: ch.primary_color || '',
    page_title: ch.page_title || '',
    header_title_mode: (ch.header_title_mode as HeaderTitleMode) || 'channel',
    show_suggested_questions: ch.show_suggested_questions !== false,
    widget_position: (ch.widget_position as WidgetPosition) || 'bottom-right',
    allow_web_search: ch.allow_web_search === true,
    allow_file_upload: ch.allow_file_upload === true,
    // Locales no longer offered (e.g. zh-CN) switch to French.
    default_locale: (ch.default_locale ? (ch.default_locale === 'en-US' ? 'en-US' : 'fr-FR') : '') as EmbedLocaleTag,
    webhook_url: ch.webhook_url || '',
    webhook_secret: '',
  }
  originsText.value = (ch.allowed_origins || []).join('\n')
  originsError.value = ''
  sitePlacements.value = ch.site_placements || []
  originType.value = sitePlacements.value.length > 0 ? 'internal' : 'external'
  sitePlacementsError.value = ''
  drawerSnippetTab.value = 'iframe'
  secureServerLangTab.value = 'node'
}

const openCreate = () => {
  wizardStep.value = 0
  channelNameTouched.value = false
  editingId.value = ''
  editingEnabled.value = true
  createAgentId.value = filterAgentId.value || ''
  form.value = defaultForm()
  applyDefaultChannelNameIfNeeded()
  originsText.value = ''
  originsError.value = ''
  originType.value = 'external'
  sitePlacements.value = []
  sitePlacementsError.value = ''
  drawerSnippetTab.value = 'iframe'
  secureServerLangTab.value = 'node'
  showDrawer.value = true
}

const openDrawer = async (ch: EmbedChannel) => {
  channelNameTouched.value = true
  fillFormFromChannel(ch)
  goToDeployStep()
  showDrawer.value = true
  try {
    const res = await getEmbedChannel(ch.id)
    if (res?.data) {
      mergeChannelDetail(res.data)
    }
  } catch {
    toast.warning(t('embedPublish.channelKeyLoadFailed'))
  }
}

const closeDrawer = () => {
  showDrawer.value = false
  wizardStep.value = 0
}

const parseOrigins = () => parseAllowedOrigins(originsText.value)

// An internal channel is allowed on the shipped site's own origin, set for the admin.
const effectiveOrigins = () => (isInternalOrigin.value ? [siteOrigin.value] : parseOrigins())

function validateSitePlacements(): boolean {
  if (!isInternalOrigin.value || sitePlacements.value.length > 0) return true
  sitePlacementsError.value = t('embedPublish.sitePlacementsRequired')
  toast.warning(sitePlacementsError.value)
  return false
}

const originsValidationMessage = (error: AllowedOriginsValidationError) => {
  if (error.code === 'required') return t('embedPublish.originsRequired')
  if (error.code === 'wildcard_prod') return t('embedPublish.originsWildcardProd')
  return t('embedPublish.originsInvalid', { origin: error.origin })
}

const mapOriginsApiError = (message: string): string | null => {
  if (message === 'at least one allowed origin is required') {
    return t('embedPublish.originsRequired')
  }
  if (message === "wildcard origin '*' is not allowed in production") {
    return t('embedPublish.originsWildcardProd')
  }
  const invalidMatch = message.match(/^invalid allowed origin: "(.+)"$/)
  if (invalidMatch) {
    return t('embedPublish.originsInvalid', { origin: invalidMatch[1] })
  }
  return null
}

const saveForm = async () => {
  if (!isAdmin.value) return
  if (!createAgentId.value) {
    toast.warning(t('integrations.selectAgentHint'))
    return
  }
  if (!validateSitePlacements()) return
  const originsValidation = validateAllowedOrigins(effectiveOrigins())
  if (!originsValidation.ok) {
    originsError.value = originsValidationMessage(originsValidation.error)
    toast.warning(originsError.value)
    return
  }
  originsError.value = ''
  saving.value = true
  try {
    const payload = {
      name: resolvedEmbedChannelName(),
      welcome_message: form.value.welcome_message,
      allowed_origins: originsValidation.origins,
      rate_limit_per_minute: form.value.rate_limit_per_minute,
      rate_limit_per_day: form.value.rate_limit_per_day,
      primary_color: form.value.primary_color,
      page_title: form.value.page_title,
      header_title_mode: form.value.header_title_mode,
      show_suggested_questions: form.value.show_suggested_questions,
      widget_position: form.value.widget_position,
      allow_web_search: form.value.allow_web_search,
      allow_file_upload: form.value.allow_file_upload,
      default_locale: form.value.default_locale || '',
      webhook_url: form.value.webhook_url || '',
      webhook_secret: form.value.webhook_secret || undefined,
      enabled: editingId.value ? editingEnabled.value : true,
      agent_id: createAgentId.value,
      ...(canUseSitePlacements.value ? { site_placements: isInternalOrigin.value ? sitePlacements.value : [] } : {}),
    }
    if (editingId.value) {
      const previousAgentId = drawerChannel.value?.agent_id
      const res = await updateEmbedChannel(editingId.value, payload)
      await saveAgentAvatar(createAgentId.value)
      toast.success(t('embedPublish.updated'))
      const saved = res?.data
      await load()
      const updated = saved ?? channels.value.find((ch) => ch.id === editingId.value)
      if (updated) {
        fillFormFromChannel(updated)
        if (previousAgentId && updated.agent_id !== previousAgentId) {
          clearEmbedStoredChatSession(updated.id)
          if (previewVisible.value) {
            previewChannel.value = updated
            previewNonce.value += 1
          }
        }
      }
    } else {
      const targetAgentId = createAgentId.value
      if (!targetAgentId) {
        toast.warning(t('integrations.selectAgentHint'))
        return
      }
      const res = await createEmbedChannel(targetAgentId, payload)
      await saveAgentAvatar(targetAgentId)
      if (res?.data?.publish_token) {
        revealedTokens[res.data.id] = true
        toast.success(t('embedPublish.createdWithToken'))
      } else {
        toast.success(t('embedPublish.created'))
      }
      await load()
      if (res?.data?.id) {
        const created = channels.value.find((ch) => ch.id === res.data.id) ?? res.data
        if (created) {
          mergeChannelDetail({ ...created, ...res.data })
          fillFormFromChannel(allChannels.value.find((ch) => ch.id === res.data.id) ?? created)
          wizardStep.value = stepTitles.value.length - 1
        }
      }
    }
  } catch (err: any) {
    const apiMsg = typeof err?.message === 'string' ? err.message : ''
    const originsMsg = apiMsg ? mapOriginsApiError(apiMsg) : null
    if (originsMsg) {
      originsError.value = originsMsg
      toast.warning(originsMsg)
      return
    }
    toast.error(apiMsg || t('embedPublish.saveFailed'))
  } finally {
    saving.value = false
  }
}

const openPreviewFromDrawer = async () => {
  const ch = drawerChannel.value
  if (!ch) return
  const mode = drawerSnippetTab.value === 'secure' || drawerSnippetTab.value === 'widget'
    ? 'widget'
    : 'iframe'
  await openPreviewForChannel(ch, { useDraft: true, mode })
}

async function openPreviewForChannel(
  ch: EmbedChannel,
  opts?: { useDraft?: boolean; mode?: 'iframe' | 'widget' },
) {
  previewLoading.value = true
  try {
    const agentId = ((opts?.useDraft ? createAgentId.value : '') || ch.agent_id)
    if (agentId) {
      clearEmbedStoredChatSessionIfAgentMismatch(ch.id, agentId)
    }
    let token = tokenFor(ch)
    if (!token) {
      const res = await issueEmbedPreviewSession(ch.id)
      token = res?.data?.session_token || ''
      if (!token) {
        toast.warning(t('embedPublish.previewUnavailable'))
        return
      }
    }
    previewMode.value = opts?.mode ?? 'iframe'
    previewChannel.value = {
      ...ch,
      agent_id: agentId || ch.agent_id,
      primary_color: opts?.useDraft ? form.value.primary_color : ch.primary_color,
      widget_position: (opts?.useDraft ? form.value.widget_position : ch.widget_position) as WidgetPosition,
      default_locale: opts?.useDraft ? (form.value.default_locale || ch.default_locale) : ch.default_locale,
    }
    previewToken.value = token
    previewLocale.value = (opts?.useDraft ? form.value.default_locale : '') || ch.default_locale || ''
    previewNonce.value += 1
    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur()
    }
    if (previewVisible.value) {
      previewVisible.value = false
      await nextTick()
    }
    previewVisible.value = true
  } catch {
    toast.error(t('embedPublish.previewUnavailable'))
  } finally {
    previewLoading.value = false
  }
}

const copySecureServerExample = async () => {
  await copyWithToast(secureServerExample.value, 'embedPublish.copied')
}

const copyDrawerSnippet = async () => {
  await copyWithToast(drawerSnippet.value, 'embedPublish.copied')
}

const performRotate = async (id: string) => {
  rotating.value = true
  try {
    const res = await rotateEmbedToken(id)
    if (res?.data?.publish_token) {
      mergeChannelDetail(res.data)
      revealedTokens[id] = true
      toast.success(t('embedPublish.resetKeySuccess'))
    } else {
      toast.error(t('embedPublish.resetKeyFailed'))
    }
    await load()
  } catch {
    toast.error(t('embedPublish.resetKeyFailed'))
  } finally {
    rotating.value = false
  }
}

const removeChannel = async (id: string) => {
  await deleteEmbedChannel(id)
  if (editingId.value === id) closeDrawer()
  await load()
  toast.success(t('embedPublish.deleted'))
}

const toggleEnabled = async (ch: EmbedChannel, enabled: boolean) => {
  await updateEmbedChannel(ch.id, {
    name: ch.name,
    welcome_message: ch.welcome_message,
    allowed_origins: ch.allowed_origins,
    rate_limit_per_minute: ch.rate_limit_per_minute,
    rate_limit_per_day: ch.rate_limit_per_day,
    primary_color: ch.primary_color,
    page_title: ch.page_title,
    header_title_mode: ch.header_title_mode || 'channel',
    show_suggested_questions: ch.show_suggested_questions !== false,
    widget_position: ch.widget_position,
    enabled,
  })
  await load()
}
</script>

<style scoped lang="less">
@import './css/channel-panel-list.less';

.embed-panel {
  display: flex;
  flex-direction: column;
}

.im-steps {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--td-component-stroke);
  padding-bottom: 12px;
}

// Étapes : Button shadcn (ghost) ; ce bloc garde seulement les couleurs d'état.
.im-step {
  color: var(--muted-foreground);

  &:hover {
    color: var(--foreground);
  }
}

.im-step-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.im-step.active {
  color: var(--td-brand-color);
  font-weight: 500;
}

.im-step.done {
  color: var(--td-text-color-secondary);
  font-weight: 500;
}

.im-step-num {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--app-text-xs);
  font-weight: 600;
  border: 1px solid var(--td-component-stroke);
  color: var(--td-text-color-placeholder);
  background: transparent;
}

.im-step.active .im-step-num {
  background: var(--td-brand-color);
  color: var(--primary-foreground);
  border-color: var(--td-brand-color);
}

.im-step.done .im-step-num {
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-brand-color);
  border-color: var(--td-component-stroke);
}

.im-step-check {
  font-size: var(--app-text-sm);
}

.im-step-body {
  display: flex;
  flex-direction: column;
  gap: 0;
}

/* ---------- Drawer form (matches ModelEditorDialog rhythm) ---------- */
:deep(.embed-drawer__section.setting-drawer__section) {
  gap: 10px;
  padding: 10px 0 14px;
}

.form-item {
  margin-bottom: 0;
}

.form-label {
  display: block;
  margin-bottom: 6px;
  font-size: var(--app-text-md);
  font-weight: 500;
  color: var(--td-text-color-primary);
  line-height: 1.4;

  &--inline {
    margin-bottom: 0;
  }
}

.form-desc {
  margin: 4px 0 0;
  font-size: var(--app-text-sm);
  line-height: 1.45;
  color: var(--td-text-color-placeholder);

  &--block {
    margin: -2px 0 0;
    color: var(--td-text-color-secondary);
  }

  &--error {
    color: var(--td-error-color);
  }

  &--warn {
    color: var(--td-warning-color);
  }
}

.form-number {
  width: 100%;
  max-width: 200px;
}

.enable-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 32px;

  .form-desc {
    margin-top: 4px;
  }
}

.settings-group {
  display: flex;
  flex-direction: column;
  gap: 0;
  margin-top: -4px;
}

.setting-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--td-component-stroke);

  &:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }
}

.setting-info {
  flex: 1;
  min-width: 0;
  max-width: 72%;
  padding-right: 8px;

  label {
    display: block;
    margin: 0 0 4px;
    font-size: var(--app-text-md);
    font-weight: 500;
    color: var(--td-text-color-primary);
    line-height: 1.4;
  }

  .desc {
    margin: 0;
    font-size: var(--app-text-sm);
    line-height: 1.45;
    color: var(--td-text-color-placeholder);

    &--warn {
      margin-top: 4px;
      color: var(--td-warning-color);
    }
  }
}

.setting-control {
  flex-shrink: 0;
  padding-top: 2px;
}

.deploy-hint {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  border: 1px dashed var(--td-component-stroke);

  &__icon {
    flex-shrink: 0;
    margin-top: 1px;
    color: var(--td-brand-color);
    font-size: var(--app-text-xl);
  }

  p {
    margin: 0;
    font-size: var(--app-text-md);
    line-height: 1.5;
    color: var(--td-text-color-secondary);
  }
}

.embed-token-warning {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 12px;
  padding: 12px 14px;
  border-radius: var(--app-radius-md);
  background: var(--td-warning-color-1);
  border: 1px solid var(--td-warning-color-3);

  &__icon {
    flex-shrink: 0;
    margin-top: 1px;
    color: var(--td-warning-color);
    font-size: var(--app-text-xl);
  }

  p {
    margin: 0;
    font-size: var(--app-text-md);
    line-height: 1.5;
    color: var(--td-text-color-secondary);
  }
}

.settings-group__field {
  padding: 12px 0;
  border-bottom: 1px solid var(--td-component-stroke);

  &:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }

  .form-label {
    display: block;
    margin-bottom: 6px;
  }

  .form-desc {
    margin-top: 6px;
  }
}

.deploy-block {
  padding: 16px 0;
  border-bottom: 1px solid var(--td-component-stroke);

  &:first-of-type {
    padding-top: 4px;
  }

  &:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }

  &__title {
    margin: 0 0 4px;
    font-size: var(--app-text-base);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }

  &__desc {
    margin: 0 0 12px;
    font-size: var(--app-text-sm);
    line-height: 1.5;
    color: var(--td-text-color-secondary);
  }
}

.channel-key-control {
  display: flex;
  align-items: center;
  gap: 4px;
}

.channel-key-input {
  flex: 1;
  min-width: 0;
}

.mono-text-input :deep(input) {
  font-family: var(--app-font-family-mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: var(--app-text-sm);
}

.snippet-tabs {
  margin-bottom: 4px;
}

.server-lang-tabs {
  margin-top: 4px;
}

.snippet-scenario {
  margin: 0 0 8px;
  font-size: var(--app-text-sm);
  line-height: 1.45;
  color: var(--td-text-color-secondary);
}

.snippet-note {
  margin: 0 0 10px;
  padding: 8px 10px;
  border-radius: var(--app-radius-sm);
  font-size: var(--app-text-sm);
  line-height: 1.45;
  color: var(--td-text-color-secondary);
  background: color-mix(in srgb, var(--td-warning-color) 8%, var(--td-bg-color-container));
  border: 1px solid color-mix(in srgb, var(--td-warning-color) 20%, transparent);
}

.snippet-note--ok {
  background: color-mix(in srgb, var(--td-success-color) 8%, var(--td-bg-color-container));
  border-color: color-mix(in srgb, var(--td-success-color) 20%, transparent);
}

.code-panel {
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  overflow: hidden;

  &__toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 10px;
    border-bottom: 1px solid var(--td-component-stroke);
    background: var(--td-bg-color-container);
  }

  &__label {
    font-size: var(--app-text-sm);
    font-weight: 500;
    color: var(--td-text-color-secondary);
  }

  &__actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  &__pre {
    margin: 0;
    padding: 10px 12px;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: var(--app-text-sm);
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-all;
    color: var(--td-text-color-primary);
    max-height: 180px;
    overflow: auto;
  }
}

.widget-preview {
  border: 1px dashed var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  padding: 6px;
  background: var(--td-bg-color-secondarycontainer);
  width: 100%;
}

.preview-surface {
  position: relative;
  height: 88px;
  border-radius: var(--app-radius-sm);
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  overflow: hidden;
}

.embed-avatar-choices {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.embed-avatar-choice {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  padding: 3px;
  border: 2px solid transparent;
  border-radius: 50%;
  background: var(--muted, transparent);
  cursor: pointer;

  &.is-selected {
    border-color: var(--primary, currentColor);
  }

  &:focus-visible {
    outline: 2px solid var(--primary, currentColor);
    outline-offset: 2px;
  }

  &:disabled {
    cursor: not-allowed;
    opacity: .6;
  }
}

.embed-avatar-photo {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
}

.preview-launcher {
  position: absolute;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 50%;
  color: var(--primary-foreground);
  font-size: var(--app-text-xl);
  line-height: 1;
  box-shadow: 0 3px 10px rgba(0, 0, 0, 0.12);
  cursor: default;
}

.pos-bottom-right .preview-launcher {
  right: 10px;
  bottom: 10px;
}

.pos-bottom-left .preview-launcher {
  left: 10px;
  bottom: 10px;
}

.pos-top-right .preview-launcher {
  left: auto;
  right: 10px;
  top: 10px;
}

.pos-top-left .preview-launcher {
  left: 10px;
  top: 10px;
}
</style>
