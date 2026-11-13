<template>
  <div class="share-to-space-panel gs-ui">
    <div class="share-panel-header">
      <div class="share-panel-header-row">
        <div class="share-panel-titlewrap">
          <h2 class="share-panel-title">{{ $t('organization.share.title') }}</h2>
          <Popover>
            <PopoverTrigger as-child>
              <button type="button" class="share-hint-trigger-btn" :aria-label="$t('knowledgeEditor.share.hintTitle')"
                :title="$t('knowledgeEditor.share.hintTitle')">
                <AppIcon name="info-circle" size="16" />
              </button>
            </PopoverTrigger>
            <PopoverContent align="start" class="w-[min(400px,calc(100vw-24px))] max-h-[min(280px,65vh)] overflow-hidden p-0">
              <div class="share-hint-popover">
                <p class="share-hint-title">{{ $t('knowledgeEditor.share.hintTitle') }}</p>
                <p class="share-hint-desc">{{ $t('knowledgeEditor.share.tip1') }}</p>
                <p class="share-hint-desc">{{ $t('knowledgeEditor.share.tip2') }}</p>
              </div>
            </PopoverContent>
          </Popover>
        </div>
      </div>
      <p class="share-panel-desc">{{ $t('knowledgeEditor.share.description') }}</p>
    </div>

    <div class="share-panel-list-wrap">
      <div class="share-panel-list-header">
        <div class="share-panel-titlewrap">
          <span class="share-panel-list-title">{{ $t('organization.share.sharedTo') }}</span>
          <span class="share-panel-count-badge">{{ filteredShares.length }}</span>
        </div>
        <div class="share-panel-actions">
          <div class="share-panel-search">
            <InputGroup class="h-8">
              <InputGroupAddon><SearchIcon /></InputGroupAddon>
              <InputGroupInput v-model="searchQuery" :placeholder="$t('organization.share.searchPlaceholder')" />
              <InputGroupAddon v-if="searchQuery" align="inline-end">
                <InputGroupButton size="icon-xs" :aria-label="$t('common.clear')" @click="searchQuery = ''">
                  <XIcon />
                </InputGroupButton>
              </InputGroupAddon>
            </InputGroup>
          </div>
          <Popover v-if="canShare" v-model:open="addPopupVisible">
            <PopoverTrigger as-child>
              <Button variant="outline" size="icon-sm" class="share-panel-add-btn"
                :title="$t('knowledgeEditor.share.addShare')" :aria-label="$t('knowledgeEditor.share.addShare')">
                <PlusIcon />
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" class="share-add-popup-overlay w-[min(360px,calc(100vw-24px))]"
              @interact-outside="keepTdesignOverlays">
              <div class="share-add-popup-inner" @click.stop>
                <div class="member-invite-popup-title">{{ $t('organization.share.addShareDialogTitle') }}</div>
                <div class="org-upgrade-fields">
                  <div class="org-upgrade-field">
                    <label class="org-upgrade-field-label">{{ $t('organization.share.selectOrg') }}</label>
                    <ShareToSpaceOrgSelect v-model="selectedOrgId" :organizations="availableOrganizations"
                      :loading="loadingOrgs" />
                  </div>
                  <div class="org-upgrade-field org-upgrade-field--last">
                    <label class="org-upgrade-field-label">{{ $t('organization.share.permission') }}</label>
                    <Select v-model="selectedPermission">
                      <SelectTrigger class="w-full" :aria-label="$t('organization.share.permission')">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="viewer">{{ $t('organization.share.permissionReadonly') }}</SelectItem>
                        <SelectItem value="editor">{{ $t('organization.share.permissionEditable') }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <p class="member-form-hint">{{ $t('organization.share.permissionTip') }}</p>
                  </div>
                </div>
                <div class="invite-popup-footer">
                  <Button variant="outline" :disabled="submitting" @click="addPopupVisible = false">
                    {{ $t('common.cancel') }}
                  </Button>
                  <Button :disabled="submitting || !selectedOrgId" @click="handleShare">
                    <Spinner v-if="submitting" />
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
        <p class="py-8 text-center text-sm text-muted-foreground">{{ searchQuery.trim()
          ? $t('organization.share.emptySearch', { q: searchQuery })
          : $t('organization.share.noShares') }}</p>
      </div>
      <div v-else class="share-panel-table-shell">
        <div class="overflow-x-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead v-for="col in shareColumns" :key="col.colKey"
                  :style="{ width: col.width ? `${col.width}px` : undefined, minWidth: col.minWidth ? `${col.minWidth}px` : undefined }">
                  {{ col.title }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="row in filteredShares" :key="row.id" class="even:bg-muted/30">
                <TableCell class="max-w-[320px]">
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
                  <div class="share-permission-cell">
                    <Select v-if="canShare" :model-value="row.permission"
                      @update:model-value="(val) => handleUpdatePermission(row, String(val))">
                      <SelectTrigger size="sm" class="share-permission-select w-full"
                        :aria-label="$t('organization.share.permission')">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="viewer">{{ $t('organization.share.permissionReadonly') }}</SelectItem>
                        <SelectItem value="editor">{{ $t('organization.share.permissionEditable') }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <Badge v-else
                      :variant="tagVariant(row.permission === 'editor' || row.permission === 'admin' ? 'warning' : 'default')">
                      {{ permissionLabel(row.permission) }}
                    </Badge>
                  </div>
                </TableCell>
                <TableCell>{{ formatShareDate(row.created_at) }}</TableCell>
                <TableCell v-if="canShare">
                  <div class="share-table-actions">
                    <GsTooltip :content="$t('organization.share.unshareAction')">
                      <Button variant="ghost" size="icon-sm" class="text-destructive hover:text-destructive"
                        :aria-label="$t('organization.share.unshareAction')" @click.stop="askUnshare(row)">
                        <Trash2Icon />
                      </Button>
                    </GsTooltip>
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
import { ref, computed, watch } from 'vue'
import { toast } from 'vue-sonner'
import { PlusIcon, SearchIcon, Trash2Icon, XIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { confirmDialog } from '@/lib/confirm'
import { keepTdesignOverlays } from '@/lib/overlay'
import { tagVariant } from '@/lib/tagVariant'
import { useI18n } from 'vue-i18n'
import { useOrganizationStore } from '@/stores/organization'
import { listKBShares } from '@/api/organization'
import type { KnowledgeBaseShare } from '@/api/organization'
import SpaceAvatar from '@/components/SpaceAvatar.vue'
import ShareToSpaceOrgSelect from '@/components/ShareToSpaceOrgSelect.vue'

const { t } = useI18n()
const orgStore = useOrganizationStore()

function getOrgForShare(organizationId: string) {
  return orgStore.organizations.find(o => o.id === organizationId)
}

interface Props {
  kbId: string
  canShare?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  canShare: false,
})

const loadingOrgs = ref(false)
const loadingShares = ref(false)
const submitting = ref(false)
const addPopupVisible = ref(false)
const searchQuery = ref('')
const selectedOrgId = ref('')
const selectedPermission = ref<'viewer' | 'editor'>('viewer')
const shares = ref<(KnowledgeBaseShare & { organization_name?: string })[]>([])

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
    const haystack = [
      share.organization_name,
      share.shared_by_username,
      permissionLabel(share.permission),
    ].filter(Boolean).join(' ').toLowerCase()
    return haystack.includes(query)
  })
})

const shareColumns = computed(() => {
  const cols = [
    { colKey: 'space', title: t('organization.share.columns.space'), ellipsis: true, minWidth: 180 },
    { colKey: 'permission', title: t('organization.share.columns.permission'), width: 132 },
    { colKey: 'created_at', title: t('organization.share.columns.sharedAt'), width: 154 },
  ]
  if (props.canShare) {
    cols.push({ colKey: 'actions', title: t('organization.share.columns.operations'), width: 72, align: 'left' } as typeof cols[number])
  }
  return cols
})

function permissionLabel(permission: string) {
  if (permission === 'editor' || permission === 'admin') {
    return t('organization.share.permissionEditable')
  }
  return t('organization.share.permissionReadonly')
}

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
  if (!props.kbId) return
  loadingShares.value = true
  try {
    const result = await listKBShares(props.kbId)
    if (result.success && result.data) {
      const sharesData = (result.data as { shares?: KnowledgeBaseShare[] }).shares || result.data
      const sharesList = Array.isArray(sharesData) ? sharesData : []
      shares.value = sharesList.map((share: KnowledgeBaseShare) => ({
        ...share,
        organization_name: share.organization_name || orgStore.organizations.find(o => o.id === share.organization_id)?.name || share.organization_id
      }))
    }
  } catch (e) {
    console.error('Failed to load shares:', e)
  } finally {
    loadingShares.value = false
  }
}

async function handleShare() {
  if (!selectedOrgId.value) return

  submitting.value = true
  try {
    const result = await orgStore.shareKnowledgeBase(props.kbId, {
      organization_id: selectedOrgId.value,
      permission: selectedPermission.value
    })
    if (result.success) {
      toast.success(t('organization.share.shareSuccess'))
      selectedOrgId.value = ''
      selectedPermission.value = 'viewer'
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

async function handleUpdatePermission(share: KnowledgeBaseShare, newPermission: string) {
  if (share.permission === newPermission) return

  try {
    const result = await orgStore.changeKnowledgeBaseSharePermission(props.kbId, share.id, {
      permission: newPermission as 'viewer' | 'editor'
    })
    if (result.success) {
      toast.success(t('organization.roleUpdated'))
      await loadShares()
    } else {
      toast.error(result.message || t('organization.roleUpdateFailed'))
    }
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : t('organization.roleUpdateFailed')
    toast.error(message)
  }
}

function askUnshare(share: KnowledgeBaseShare & { organization_name?: string }) {
  void confirmDialog({
    title: t('knowledgeEditor.share.unshareConfirm', { name: share.organization_name }),
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
    destructive: true,
    onConfirm: () => handleUnshare(share),
  })
}

async function handleUnshare(share: KnowledgeBaseShare) {
  try {
    const result = await orgStore.unshareKnowledgeBase(
      props.kbId,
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

watch(() => props.kbId, async (newKbId) => {
  if (newKbId) {
    await Promise.all([loadOrganizations(), loadShares()])
  }
}, { immediate: true })
</script>

<style scoped lang="less">
@import '@/components/share-to-space-panel.less';
</style>

<style lang="less">
@import '@/components/share-to-space-panel.overlay.less';
</style>
