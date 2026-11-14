<template>
  <!-- "My invitations" inbox as a dialog. The previous version of
       this was a full /platform/invitations route, but the inbox is
       intrinsically transient — open it, act, dismiss — and a modal
       keeps the user in whatever context the bell icon was clicked
       from rather than yanking them to a separate page. The trigger
       lives in UserMenu's avatar-row bell. -->
  <Dialog v-model:open="visibleModel">
    <DialogContent class="max-h-[85vh] overflow-y-auto sm:max-w-[540px]">
    <DialogHeader>
      <DialogTitle>{{ $t('tenantInvitation.myInbox.title') }}</DialogTitle>
      <DialogDescription class="my-invitations-desc">{{ $t('tenantInvitation.myInbox.description') }}</DialogDescription>
    </DialogHeader>

    <div v-if="loading" class="loading-inline">
      <Spinner />
      <span>{{ $t('tenantMember.loading') }}</span>
    </div>

    <div v-else-if="error" class="error-inline">
      <Alert variant="destructive">
        <AlertDescription class="flex items-center justify-between gap-3">
          <span>{{ error }}</span>
          <Button size="sm" variant="outline" @click="reload">{{ $t('tenantMember.retry') }}</Button>
        </AlertDescription>
      </Alert>
    </div>

    <div v-else-if="invitations.length === 0" class="empty-state">
      <p class="py-8 text-center text-sm text-muted-foreground">{{ $t('tenantInvitation.myInbox.empty') }}</p>
    </div>

    <ul v-else class="invitation-list">
      <li v-for="row in invitations" :key="row.id" class="invitation-card">
        <div class="invitation-card-main">
          <div class="invitation-card-header">
            <span class="tenant-name">
              {{ row.tenant_name || $t('tenantInvitation.myInbox.tenantLabel') + ' #' + row.tenant_id }}
            </span>
            <Badge :variant="tagVariant(roleTagTheme(row.role))">
              {{ $t('tenantMember.role.' + row.role) }}
            </Badge>
          </div>
          <div class="invitation-card-meta">
            <span class="meta-row">
              <AppIcon name="user" :size="14" class="meta-icon" />
              <span class="meta-label">{{ $t('tenantInvitation.myInbox.from') }}{{ $t('common.colonSeparator') }}</span>
              <span class="meta-value">{{ inviterDisplay(row) }}</span>
            </span>
            <span class="meta-row">
              <AppIcon name="time" :size="14" class="meta-icon" />
              <span class="meta-value">
                {{ $t('tenantInvitation.myInbox.expiresIn', { date: formatDate(row.expires_at) }) }}
              </span>
            </span>
            <span v-if="row.message" class="meta-row meta-row--message">
              <AppIcon name="chat" :size="14" class="meta-icon" />
              <span class="meta-label">{{ $t('tenantInvitation.myInbox.messageLabel') }}{{ $t('common.colonSeparator') }}</span>
              <span class="meta-value">{{ row.message }}</span>
            </span>
          </div>
        </div>
        <div class="invitation-card-actions">
          <Button size="sm" :disabled="acting === row.id" @click="onAccept(row)">
            <Spinner v-if="acting === row.id" />
            {{ $t('tenantInvitation.myInbox.acceptButton') }}
          </Button>
          <Button variant="outline" size="sm" :disabled="acting === row.id" @click="onDecline(row)">
            {{ $t('tenantInvitation.myInbox.declineButton') }}
          </Button>
        </div>
      </li>
    </ul>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Spinner } from '@/components/ui/spinner'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { tagVariant } from '@/lib/tagVariant'
import { useAuthStore } from '@/stores/auth'
import {
  listMyInvitations,
  acceptInvitation,
  declineInvitation,
  type TenantInvitation,
} from '@/api/tenant/invitations'
import type { TenantRole } from '@/api/tenant/members'

// v-model:visible — the parent (UserMenu) owns the open/close state
// so the bell icon stays the single source of truth. Reload is run
// on every open transition so the list reflects accept/decline
// actions taken in another tab while the dialog was closed.
const props = defineProps<{ visible: boolean }>()
const emit = defineEmits<{ (e: 'update:visible', v: boolean): void }>()
const visibleModel = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const { t, locale } = useI18n()
const authStore = useAuthStore()

const invitations = ref<TenantInvitation[]>([])
const loading = ref(false)
const error = ref('')
const acting = ref<number | null>(null)

function roleTagTheme(role: TenantRole): 'primary' | 'warning' | 'success' | 'default' {
  switch (role) {
    case 'owner':
      return 'primary'
    case 'admin':
      return 'warning'
    case 'contributor':
      return 'success'
    default:
      return 'default'
  }
}

function inviterDisplay(row: TenantInvitation): string {
  return row.inviter_name?.trim() || row.inviter_email?.trim() || row.invited_by || '—'
}

function formatDate(s: string): string {
  if (!s) return '-'
  try {
    return new Intl.DateTimeFormat(locale.value || 'fr-FR', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(s))
  } catch {
    return s
  }
}

async function reload() {
  loading.value = true
  error.value = ''
  try {
    const resp = await listMyInvitations()
    if (resp.success && resp.data) {
      invitations.value = resp.data.invitations
      authStore.setPendingInvitationCount(
        invitations.value.filter((i) => i.status === 'pending').length,
      )
    } else {
      error.value = resp.message || t('tenantInvitation.errors.generic')
    }
  } catch (err: any) {
    error.value = err?.message || t('tenantInvitation.errors.generic')
  } finally {
    loading.value = false
  }
}

async function onAccept(row: TenantInvitation) {
  acting.value = row.id
  try {
    const resp = await acceptInvitation(row.id)
    if (resp.success) {
      invitations.value = invitations.value.filter((x) => x.id !== row.id)
      authStore.setPendingInvitationCount(Math.max(0, authStore.pendingInvitationCount - 1))
      await authStore.refreshFromAuthMe()
      toast.success(
        t('tenantInvitation.myInbox.acceptSuccess', {
          tenant: row.tenant_name || `#${row.tenant_id}`,
        }),
      )
    } else {
      toast.error(resp.message || t('tenantInvitation.errors.generic'))
    }
  } catch (err: any) {
    const status = err?.status
    if (status === 404) toast.error(t('tenantInvitation.errors.notFound'))
    else if (status === 403) toast.error(t('tenantInvitation.errors.forbidden'))
    else if (status === 409) toast.error(err?.message || t('tenantInvitation.errors.notPending'))
    else toast.error(err?.message || t('tenantInvitation.errors.generic'))
  } finally {
    acting.value = null
  }
}

async function onDecline(row: TenantInvitation) {
  acting.value = row.id
  try {
    const resp = await declineInvitation(row.id)
    if (resp.success) {
      invitations.value = invitations.value.filter((x) => x.id !== row.id)
      authStore.setPendingInvitationCount(Math.max(0, authStore.pendingInvitationCount - 1))
      toast.success(t('tenantInvitation.myInbox.declineSuccess'))
    } else {
      toast.error(resp.message || t('tenantInvitation.errors.generic'))
    }
  } catch (err: any) {
    const status = err?.status
    if (status === 404) toast.error(t('tenantInvitation.errors.notFound'))
    else if (status === 403) toast.error(t('tenantInvitation.errors.forbidden'))
    else if (status === 409) toast.error(err?.message || t('tenantInvitation.errors.notPending'))
    else toast.error(err?.message || t('tenantInvitation.errors.generic'))
  } finally {
    acting.value = null
  }
}

// Refetch on every open. Costs one round-trip but the user clicked
// here specifically to see the latest state; serving stale data
// would only confuse the empty-state vs "1 invitation" cases.
watch(
  () => props.visible,
  (v) => {
    if (v) reload()
  },
)
</script>

<style lang="less" scoped>
.my-invitations-desc {
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-md);
  line-height: 1.55;
  margin: 0 0 16px 0;
}

.loading-inline,
.error-inline {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
}

.empty-state {
  padding: 16px 0 8px;
  display: flex;
  justify-content: center;
}

.invitation-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  /* Cap height so a user with many invitations can scroll within
     the dialog rather than the dialog growing past the viewport. */
  max-height: 60vh;
  overflow-y: auto;
}

.invitation-card {
  display: flex;
  align-items: stretch;
  gap: 12px;
  padding: 12px 14px;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);

  .invitation-card-main {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .invitation-card-header {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;

    .tenant-name {
      font-size: var(--app-text-base);
      font-weight: 600;
      color: var(--td-text-color-primary);
    }
  }

  .invitation-card-meta {
    display: flex;
    flex-direction: column;
    gap: 3px;
    color: var(--td-text-color-secondary);
    font-size: var(--app-text-sm);

    .meta-row {
      display: inline-flex;
      align-items: center;
      gap: 4px;

      .meta-icon {
        color: var(--td-text-color-placeholder);
        flex-shrink: 0;
      }

      .meta-value {
        color: var(--td-text-color-primary);
      }

      &--message {
        align-items: flex-start;

        .meta-icon {
          margin-top: 2px;
        }

        .meta-value {
          word-break: break-word;
        }
      }
    }
  }

  .invitation-card-actions {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    justify-content: center;
    gap: 6px;
    flex-shrink: 0;
  }
}
</style>
