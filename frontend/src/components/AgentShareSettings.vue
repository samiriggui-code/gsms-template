<template>
  <div class="share-to-space-panel gs-ui">
    <div class="share-panel-header">
      <div class="share-panel-header-row">
        <div class="share-panel-titlewrap">
          <h2 class="share-panel-title">{{ $t('organization.share.title') }}</h2>
          <!-- Au clic (et au toucher sur téléphone) plutôt qu'au survol. -->
          <Popover>
            <PopoverTrigger as-child>
              <Button type="button" variant="ghost" size="icon-xs"
                class="size-[22px] text-muted-foreground hover:bg-secondary hover:text-primary [&_svg:not([class*='size-'])]:size-4"
                :aria-label="$t('agent.shareScope.title')"
                :title="$t('agent.shareScope.title')">
                <AppIcon name="info-circle" :size="16" />
              </Button>
            </PopoverTrigger>
            <PopoverContent align="start" class="wk-popover share-hint-popup-overlay gs-ui w-auto max-w-[360px]"
              :style="shareHintPopupInnerStyle">
              <div class="share-hint-popover">
                <p class="share-hint-title">{{ $t('agent.shareScope.title') }}</p>
                <p class="share-hint-desc">{{ $t('organization.share.agentShareDesc') }}</p>
                <p v-if="agent?.config" class="share-hint-desc">{{ $t('agent.shareScope.desc') }}</p>
              </div>
            </PopoverContent>
          </Popover>
        </div>
      </div>
      <p class="share-panel-desc">{{ $t('organization.share.agentShareDesc') }}</p>
      <Alert v-if="sharesSkillSecrets" class="share-panel-alert border-warning/40 text-warning">
        <AppIcon name="error-circle" />
        <AlertDescription class="text-warning">{{ $t('agent.shareScope.skillSecretsWarning') }}</AlertDescription>
      </Alert>
    </div>

    <div class="share-panel-list-wrap">
      <div class="share-panel-list-header">
        <div class="share-panel-titlewrap">
          <span class="share-panel-list-title">{{ $t('organization.share.sharedTo') }}</span>
          <span class="share-panel-count-badge">{{ filteredShares.length }}</span>
        </div>
        <div class="share-panel-actions">
          <div class="share-panel-search">
            <GsSearchInput v-model="searchQuery" class="h-8" :placeholder="$t('organization.share.searchPlaceholder')" />
          </div>
          <Popover v-model:open="addPopupVisible">
<PopoverTrigger as-child><Button variant="outline" size="icon-sm" :title="$t('knowledgeEditor.share.addShare')" :aria-label="$t('knowledgeEditor.share.addShare')" class="share-panel-add-btn border-primary text-primary hover:text-primary"><AppIcon name="add" />
              
            </Button></PopoverTrigger>
<PopoverContent class="gs-ui w-auto p-1 share-add-popup-overlay">
              <div class="share-add-popup-inner" @click.stop>
                <div class="member-invite-popup-title">{{ $t('organization.share.addShareDialogTitle') }}</div>
                <div class="org-upgrade-fields">
                  <div class="org-upgrade-field org-upgrade-field--last">
                    <label class="org-upgrade-field-label">{{ $t('organization.share.selectOrg') }}</label>
                    <ShareToSpaceOrgSelect v-model="selectedOrgId" :organizations="availableOrganizations"
                      :loading="loadingOrgs" />
                  </div>
                </div>
                <div class="invite-popup-footer">
                  <Button variant="outline" :disabled="submitting" @click="addPopupVisible = false">
                    {{ $t('common.cancel') }}
                  </Button>
                  <Button :disabled="(!selectedOrgId) || (submitting)" @click="handleShare"><Spinner v-if="submitting" />
                    {{ $t('knowledgeEditor.share.addShare') }}
                  </Button>
                </div>
              </div>
            </PopoverContent>
</Popover>
        </div>
      </div>

      <div v-if="loadingShares && shares.length === 0" class="share-panel-loading">
        <Spinner />
        <span>{{ $t('organization.share.loading') }}</span>
      </div>
      <div v-else-if="filteredShares.length === 0" class="share-panel-empty">
        <Empty><EmptyDescription>{{ searchQuery.trim()
          ? $t('organization.share.emptySearch', { q: searchQuery })
          : $t('organization.share.noShares') }}</EmptyDescription></Empty>
      </div>
      <div v-else class="share-panel-table-shell">
        <div class="relative overflow-x-auto rounded-md border">
          <div v-if="loadingShares" class="absolute inset-0 z-[1] grid place-items-center bg-background/60"><Spinner /></div>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead v-for="col in shareColumns" :key="col.colKey"
                  :style="{ width: col.width ? `${col.width}px` : undefined, minWidth: col.minWidth ? `${col.minWidth}px` : undefined }">
                  {{ col.title }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(row, ri) in filteredShares" :key="row.id" :class="{ 'bg-muted/40': ri % 2 === 1 }">
                <TableCell class="max-w-0">
                  <div class="share-space-cell">
                    <span class="share-space-name">
                      <SpaceAvatar :name="row.organization_name || ''"
                        :avatar="getOrgForShare(row.organization_id)?.avatar" size="small" />
                      <span class="share-space-name-text truncate">{{ row.organization_name }}</span>
                    </span>
                    <span v-if="row.shared_by_username" class="share-space-meta">
                      {{ $t('organization.share.sharedFrom') }} {{ row.shared_by_username }}
                    </span>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant="secondary">
                    {{ $t('organization.share.permissionReadonly') }}
                  </Badge>
                </TableCell>
                <TableCell>{{ formatShareDate(row.created_at) }}</TableCell>
                <TableCell>
                  <div class="share-table-actions">
                    <GsConfirm :content="$t('knowledgeEditor.share.unshareConfirm', { name: row.organization_name })" :confirm-text="$t('common.confirm')" destructive @confirm="handleUnshare(row)">
                      <GsTooltip :content="$t('organization.share.unshareAction')" side="top">
                        <Button variant="ghost" size="icon-sm" @click.stop class="text-destructive hover:text-destructive"
                          :aria-label="$t('organization.share.unshareAction')"><AppIcon name="delete" /></Button>
                      </GsTooltip>
                    </GsConfirm>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOrganizationStore } from '@/stores/organization'
import { listAgentShares } from '@/api/organization'
import type { AgentShareResponse } from '@/api/organization'
import type { CustomAgent } from '@/api/agent'
import SpaceAvatar from '@/components/SpaceAvatar.vue'
import ShareToSpaceOrgSelect from '@/components/ShareToSpaceOrgSelect.vue'

const { t } = useI18n()
const orgStore = useOrganizationStore()

function getOrgForShare(organizationId: string) {
  return orgStore.organizations.find(o => o.id === organizationId)
}

interface Props {
  agentId: string
  agent?: CustomAgent | null
}

const props = defineProps<Props>()

// Members run this agent's skills in this workspace's sandbox, with the
// environment values its admins configured for them, and can have the model
// print those values. Sharing stays allowed; the owner is told before sharing.
const sharesSkillSecrets = computed(() => {
  const config = props.agent?.config
  if (!config?.sandbox_config_id) return false
  return config.skills_selection_mode === 'all'
    || (config.skills_selection_mode === 'selected' && (config.selected_skills?.length ?? 0) > 0)
})

const shareHintPopupInnerStyle = {
  boxSizing: 'border-box' as const,
  padding: '0',
  width: 'min(400px, calc(100vw - 24px))',
  maxWidth: 'min(400px, calc(100vw - 24px))',
  maxHeight: 'min(280px, 65vh)',
  overflow: 'hidden',
}

const loadingOrgs = ref(false)
const loadingShares = ref(false)
const submitting = ref(false)
const addPopupVisible = ref(false)
const searchQuery = ref('')
const selectedOrgId = ref('')
const shares = ref<(AgentShareResponse & { organization_name?: string })[]>([])

const availableOrganizations = computed(() => {
  const sharedOrgIds = new Set(shares.value.map(s => s.organization_id))
  return orgStore.organizations.filter(
    (org) =>
      !sharedOrgIds.has(org.id) &&
      (org.is_owner === true || org.my_role === 'admin' || org.my_role === 'editor')
  )
})

const filteredShares = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return shares.value
  return shares.value.filter((share) => {
    const haystack = [share.organization_name, share.shared_by_username].filter(Boolean).join(' ').toLowerCase()
    return haystack.includes(query)
  })
})

const shareColumns = computed(() => [
  { colKey: 'space', title: t('organization.share.columns.space'), ellipsis: true, minWidth: 180 },
  { colKey: 'permission', title: t('organization.share.columns.permission'), width: 96 },
  { colKey: 'created_at', title: t('organization.share.columns.sharedAt'), width: 154 },
  { colKey: 'actions', title: t('organization.share.columns.operations'), width: 72, align: 'left' },
])

function formatShareDate(dateStr?: string) {
  if (!dateStr) return '—'
  const date = new Date(dateStr)
  if (Number.isNaN(date.getTime())) return dateStr
  return date.toLocaleDateString(undefined, { year: 'numeric', month: '2-digit', day: '2-digit' })
}

async function loadOrganizations() {
  loadingOrgs.value = true
  try {
    await orgStore.fetchOrganizations()
  } finally {
    loadingOrgs.value = false
  }
}

async function loadShares() {
  if (!props.agentId) return
  loadingShares.value = true
  try {
    const result = await listAgentShares(props.agentId)
    if (result.success && result.data) {
      const sharesData = (result.data as { shares?: AgentShareResponse[] }).shares || result.data
      const sharesList = Array.isArray(sharesData) ? sharesData : []
      shares.value = sharesList.map((share: AgentShareResponse) => ({
        ...share,
        organization_name: share.organization_name || orgStore.organizations.find(o => o.id === share.organization_id)?.name || share.organization_id
      }))
    }
  } catch (e) {
    console.error('Failed to load agent shares:', e)
  } finally {
    loadingShares.value = false
  }
}

async function handleShare() {
  if (!selectedOrgId.value) return
  submitting.value = true
  try {
    const result = await orgStore.shareAgent(props.agentId, {
      organization_id: selectedOrgId.value,
      permission: 'viewer'
    })
    if (result.success) {
      toast.success(t('organization.share.shareSuccess'))
      selectedOrgId.value = ''
      addPopupVisible.value = false
      await loadShares()
    } else {
      toast.error(result.message || t('organization.share.shareFailed'))
    }
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : t('organization.share.shareFailed')
    toast.error(message)
  } finally {
    submitting.value = false
  }
}

async function handleUnshare(share: AgentShareResponse) {
  try {
    const result = await orgStore.unshareAgent(
      props.agentId,
      share.id,
      share.organization_id
    )
    if (result.success) {
      toast.success(t('organization.share.unshareSuccess'))
      await loadShares()
    } else {
      toast.error(result.message || t('organization.share.unshareFailed'))
    }
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : t('organization.share.unshareFailed')
    toast.error(message)
  }
}

watch(() => props.agentId, async (newId) => {
  if (newId) await Promise.all([loadOrganizations(), loadShares()])
}, { immediate: true })

onMounted(async () => {
  if (props.agentId) await Promise.all([loadOrganizations(), loadShares()])
})

defineExpose({ loadShares })
</script>

<style scoped lang="less">
@import '@/components/share-to-space-panel.less';
</style>

<style lang="less">
@import '@/components/share-to-space-panel.overlay.less';
</style>
