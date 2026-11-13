<template>
  <section class="gs-ui user-management" :aria-label="t('system.globalSettings.userList.rowLabel')">
    <Teleport to="#system-users-actions">
      <div v-show="active">
        <CreateUserDialog v-model:visible="createVisible" :active="active" @created="fetchPage(0)" @announced="announce">
          <Button variant="ghost" size="sm" :disabled="loading || busyId !== null || resetVisibleId !== null" class="user-management__create"><AppIcon name="add" :size="16" />
            
            {{ t('system.globalSettings.createUser.action') }}
          </Button>
        </CreateUserDialog>
      </div>
    </Teleport>
    <Teleport to="#system-users-toolbar">
      <div v-show="active" class="user-management__tools">
        <GsSearchInput v-model="search" :disabled="locked" class="user-management__search"
          :placeholder="t('system.globalSettings.userList.searchPlaceholder')"
          :aria-label="t('system.globalSettings.userList.searchPlaceholder')" />
        <Button variant="ghost" size="icon" :disabled="(locked) || (loading)" :title="t('system.globalSettings.userList.refresh')" :aria-label="t('system.globalSettings.userList.refresh')" @click="fetchPage(offset)"><Spinner v-if="loading" /><AppIcon v-else name="refresh" :size="16" />
          
        </Button>
      </div>
    </Teleport>
    <Alert variant="destructive" v-if="loadError"><CircleAlertIcon /><AlertDescription>{{ loadError }}</AlertDescription></Alert>
    <div class="user-management__table">
      <div class="user-management__scroll">
        <GsDataTable :aria-label="t('system.globalSettings.userList.title')" row-key="id" :data="filteredUsers" :columns="columns" :loading="loading" size="medium" hover>
          <template #user="{ row }">
            <div class="user-management__identity">
              <span class="user-management__name">{{ row.username }}
                <span v-if="row.id === authStore.currentUserId" class="user-management__self">{{ t('common.me') }}</span>
              </span>
              <span class="user-management__email">{{ row.email }}</span>
            </div>
          </template>
          <template #status="{ row }">
            <span class="user-management__status" :class="{ 'is-active': row.is_active }">
              <span class="user-management__status-dot" aria-hidden="true" />
              {{ row.is_active ? t('system.globalSettings.userList.active') : t('system.globalSettings.userList.inactive') }}
            </span>
          </template>
          <template #role="{ row }">
            <span v-if="row.id === authStore.currentUserId" class="user-management__own-role">
              {{ t('system.globalSettings.userList.roleAdmin') }}
            </span>
            <GsSelect v-else :model-value="row.is_system_admin ? 'admin' : 'user'" :options="roleOptions"
              :aria-label="`${row.username} · ${t('system.globalSettings.userList.colRole')}`" size="sm"
              class="user-management__role" :disabled="loading || locked"
              @update:model-value="(value) => onRolePick(row, value)" />
          </template>
          <template #created="{ row }"><span class="user-management__date">{{ formatDate(row.created_at) }}</span></template>
          <template #actions="{ row }">
            <div class="user-management__actions">
              <ResetPasswordDialog :visible="resetVisibleId === row.id" :active="active" :email="row.email"
                @update:visible="value => { resetVisibleId = value ? row.id : null }"
                @busy-change="resetBusy = $event" @announced="announce">
                <Button variant="ghost" :disabled="loading || busyId !== null || resetBusy || (resetVisibleId !== null && resetVisibleId !== row.id) || createVisible || row.id === authStore.currentUserId || !row.is_active" :title="t('system.globalSettings.userList.resetPassword')" :aria-label="t('system.globalSettings.userList.resetPassword')" class="user-management__action">
                  {{ t('system.globalSettings.userList.resetPassword') }}
                </Button>
              </ResetPasswordDialog>
              <GsConfirm :content="t(row.is_active ? 'system.globalSettings.userList.confirmDisable' : 'system.globalSettings.userList.confirmEnable', { name: row.username })" :confirm-text="t(row.is_active ? 'system.globalSettings.userList.disable' : 'system.globalSettings.userList.enable')" :cancel-text="t('common.cancel')" @confirm="changeStatus(row)">
                <Button variant="ghost" :disabled="loading || locked || row.id === authStore.currentUserId" :title="t(row.is_active ? 'system.globalSettings.userList.disable' : 'system.globalSettings.userList.enable')" :aria-label="t(row.is_active ? 'system.globalSettings.userList.disable' : 'system.globalSettings.userList.enable')" class="user-management__action">
                  {{ t(row.is_active ? 'system.globalSettings.userList.disable' : 'system.globalSettings.userList.enable') }}
                </Button>
              </GsConfirm>
            </div>
          </template>
        </GsDataTable>
      </div>
      <div class="user-management__pager">
        <span class="user-management__count">{{ t('system.globalSettings.userList.pageCount', { shown: filteredUsers.length, total: users.length }) }}</span>
        <Button variant="ghost" size="icon-sm" :disabled="offset === 0 || loading || locked" :aria-label="t('system.globalSettings.userList.prev')" :title="t('system.globalSettings.userList.prev')" @click="fetchPage(offset - limit)"><AppIcon name="chevron-left" />
          
        </Button>
        <span class="user-management__page">{{ Math.floor(offset / limit) + 1 }}</span>
        <Button variant="ghost" size="icon-sm" :disabled="!hasMore || loading || locked" :aria-label="t('system.globalSettings.userList.next')" :title="t('system.globalSettings.userList.next')" @click="fetchPage(offset + limit)"><AppIcon name="chevron-right" />
          
        </Button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { CircleAlertIcon } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsDataTable from '@/components/gs/GsDataTable.vue'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import { confirmDialog } from '@/lib/confirm'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { listAllUsers, setUserStatus, promoteUserToSystemAdmin, revokeSystemAdmin, type SystemAdminUser } from '@/api/system'
import { useAuthStore } from '@/stores/auth'
import CreateUserDialog from './CreateUserDialog.vue'
import ResetPasswordDialog from './ResetPasswordDialog.vue'

const props = defineProps<{ active: boolean }>()
const emit = defineEmits<{ announced: [string] }>()
const { t, locale } = useI18n()
const authStore = useAuthStore()
const users = ref<SystemAdminUser[]>([])
const loading = ref(false)
const loadError = ref('')
const offset = ref(0)
const limit = 20
const hasMore = ref(false)
const search = ref('')
const busyId = ref<string | null>(null)
const pendingRole = ref<SystemAdminUser | null>(null)
const statusVisibleId = ref<string | null>(null)
const resetVisibleId = ref<string | null>(null)
const resetBusy = ref(false)
const createVisible = ref(false)
const locked = computed(() => busyId.value !== null || resetVisibleId.value !== null || createVisible.value)
const roleOptions = computed(() => [
  { value: 'user', label: t('system.globalSettings.userList.roleUser') },
  { value: 'admin', label: t('system.globalSettings.userList.roleAdmin') },
])
const columns = computed(() => [
  { colKey: 'user', title: t('system.globalSettings.userList.colUsername'), minWidth: 230 },
  { colKey: 'role', title: t('system.globalSettings.userList.colRole'), width: 160 },
  { colKey: 'status', title: t('system.globalSettings.userList.colStatus'), width: 100 },
  { colKey: 'created', title: t('system.globalSettings.userList.colCreated'), width: 130 },
  { colKey: 'actions', title: t('system.globalSettings.userList.colAction'), width: 170 },
])
const filteredUsers = computed(() => {
  const query = search.value.trim().toLowerCase()
  return users.value.filter(user => !query || `${user.username} ${user.email}`.toLowerCase().includes(query))
})
function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString(locale.value)
}
function errorMessage(error: any, key: string): string {
  return error?.response?.data?.error || error?.message || t(key)
}
function announce(message: string) { emit('announced', message) }
async function fetchPage(nextOffset: number) {
  if (loading.value || resetBusy.value) return
  loading.value = true
  loadError.value = ''
  pendingRole.value = null
  statusVisibleId.value = null
  try {
    const response = await listAllUsers({ offset: nextOffset, limit })
    users.value = response.users
    hasMore.value = response.has_more
    offset.value = response.offset
  } catch (error) {
    loadError.value = errorMessage(error, 'system.globalSettings.userList.loadFailed')
  } finally { loading.value = false }
}
async function changeStatus(row: SystemAdminUser) {
  if (busyId.value || row.id === authStore.currentUserId) return
  busyId.value = row.id
  try {
    const response = await setUserStatus({ user_id: row.id, is_active: !row.is_active })
    row.is_active = response.is_active
    const message = t(row.is_active ? 'system.globalSettings.userList.enabledMsg' : 'system.globalSettings.userList.disabledMsg', { name: row.username })
    toast.success(message)
    announce(message)
  } catch (error) { toast.error(errorMessage(error, 'system.globalSettings.userList.actionFailed')) }
  finally { busyId.value = null; statusVisibleId.value = null }
}
// Le choix d'un rôle demande confirmation avant l'appel (comme l'ancienne bulle de confirmation).
async function onRolePick(row: SystemAdminUser, value: unknown) {
  if (value === (row.is_system_admin ? 'admin' : 'user')) return
  pendingRole.value = row
  const ok = await confirmDialog({
    title: row.is_system_admin
      ? t('system.globalSettings.userList.confirmRevoke', { name: row.username })
      : t('system.globalSettings.userList.confirmPromote', { name: row.username }),
    confirmText: t(row.is_system_admin ? 'system.globalSettings.userList.revokeBtn' : 'system.globalSettings.userList.promoteBtn'),
    cancelText: t('common.cancel'),
  })
  if (ok) await changeRole(row)
  else if (!busyId.value) pendingRole.value = null
}

async function changeRole(row: SystemAdminUser) {
  if (busyId.value || row.id === authStore.currentUserId) return
  busyId.value = row.id
  try {
    const updated = row.is_system_admin ? await revokeSystemAdmin(row.id) : await promoteUserToSystemAdmin({ user_id: row.id })
    row.is_system_admin = updated.is_system_admin
    const message = t(row.is_system_admin ? 'system.globalSettings.userList.promotedMsg' : 'system.globalSettings.userList.revokedMsg', { name: row.username })
    toast.success(message)
    announce(message)
  } catch (error) { toast.error(errorMessage(error, 'system.globalSettings.userList.roleFailed')) }
  finally { busyId.value = null; pendingRole.value = null }
}
watch(() => props.active, active => {
  if (active && !locked.value) fetchPage(offset.value)
  if (!active) { pendingRole.value = null; statusVisibleId.value = null }
}, { immediate: true })
</script>

<style scoped lang="less" src="./userManagement.less"></style>
<style lang="less">
.user-management-role-popup, .user-management-confirm-popup { z-index: 3050 !important; }
</style>
