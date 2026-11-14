<template>
  <div class="gs-ui tenant-selector mb-3" ref="selectorRef">
    <Popover :open="showDropdown" @update:open="(open: boolean) => (open ? toggleDropdown() : closeDropdown())">
      <PopoverTrigger as-child>
        <Button
          type="button"
          variant="secondary"
          class="h-auto w-full justify-start rounded-md border border-border/60 px-3 py-2.5 text-left font-normal hover:border-border hover:bg-accent"
          :aria-expanded="showDropdown"
        >
          <div class="min-w-0 flex-1">
            <div class="mb-0.5 text-xs font-medium text-muted-foreground">{{ $t('tenant.currentTenant') }}</div>
            <div class="flex items-center justify-between gap-2">
              <span class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">{{ currentTenantName }}</span>
              <AppIcon name="swap" class="shrink-0 text-primary" />
            </div>
          </div>
        </Button>
      </PopoverTrigger>

      <PopoverContent
        align="start"
        class="gs-ui w-(--reka-popover-trigger-width) overflow-hidden rounded-lg p-0"
        @open-auto-focus.prevent
      >
        <div class="border-b border-border p-3">
          <span class="mb-2 block text-xs font-semibold text-muted-foreground">{{ $t('tenant.switchTenant') }}</span>
          <InputGroup class="h-8">
            <InputGroupAddon><SearchIcon /></InputGroupAddon>
            <InputGroupInput ref="searchInput" v-model="searchQuery" type="text" :placeholder="$t('tenant.searchPlaceholder')"
              :aria-label="$t('tenant.searchPlaceholder')"
              @keydown.esc="closeDropdown" @input="handleSearchInput" />
            <InputGroupAddon v-if="searchQuery" align="inline-end">
              <InputGroupButton size="icon-xs" :aria-label="$t('common.clear')" @click="clearSearch"><XIcon /></InputGroupButton>
            </InputGroupAddon>
          </InputGroup>
        </div>

        <div class="tenant-list max-h-[280px] overflow-y-auto p-1.5" ref="tenantListRef" @scroll="handleScroll">
          <div v-if="loading && tenants.length === 0" class="flex flex-col items-center justify-center gap-2 px-3 py-6 text-sm text-muted-foreground">
            <Spinner />
            <span>{{ $t('tenant.loading') }}</span>
          </div>

          <div v-else-if="tenants.length > 0" class="flex flex-col gap-0.5">
            <Item v-for="tenant in tenants" :key="tenant.id"
              as="button" type="button" size="sm"
              class="w-full flex-nowrap gap-2.5 rounded-sm px-2.5 py-2 text-left hover:bg-secondary"
              :class="{ 'bg-primary/10 hover:bg-primary/10': isSelected(tenant.id) }"
              :aria-current="isSelected(tenant.id) ? 'true' : undefined"
              @click="selectTenant(tenant.id)">
              <ItemMedia
                class="size-8 rounded-sm text-sm font-semibold"
                :class="isSelected(tenant.id) ? 'bg-primary text-primary-foreground' : 'bg-secondary text-muted-foreground'"
              >
                {{ tenant.name.charAt(0).toUpperCase() }}
              </ItemMedia>
              <ItemContent class="min-w-0 gap-px">
                <ItemTitle class="w-full truncate font-normal" :class="{ 'font-medium text-primary': isSelected(tenant.id) }">{{ tenant.name }}</ItemTitle>
                <span class="text-xs text-muted-foreground">ID: {{ tenant.id }}</span>
              </ItemContent>
              <AppIcon v-if="isSelected(tenant.id)" name="check" :size="16" class="shrink-0 text-primary" />
            </Item>
          </div>

          <div v-else class="flex flex-col items-center justify-center gap-2 px-3 py-6 text-sm text-muted-foreground">
            <span>{{ $t('tenant.noMatch') }}</span>
          </div>

          <div v-if="loading && tenants.length > 0" class="flex justify-center p-2">
            <Spinner />
          </div>
        </div>

        <!-- 自助创建入口与 /auth/me 返回的后端能力保持一致。 -->
        <div v-if="authStore.canCreateTenant" class="mx-1.5 mt-1 mb-1.5 border-t border-border pt-1">
          <Button type="button" variant="ghost" class="w-full justify-start px-3 text-primary hover:bg-primary/10 hover:text-primary" @click="openCreateDialog">
            <AppIcon name="add" class="shrink-0" />
            <span class="min-w-0 flex-1 truncate text-left">{{ $t('tenant.create.action') }}</span>
          </Button>
        </div>
      </PopoverContent>
    </Popover>

    <!-- 创建工作区弹窗：复用共享组件，TenantSelector 与 UserMenu 都用它 -->
    <CreateTenantDialog v-model:visible="createDialogVisible" @created="onTenantCreated" />
  </div>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Spinner } from '@/components/ui/spinner'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group'
import { Item, ItemContent, ItemMedia, ItemTitle } from '@/components/ui/item'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { SearchIcon, XIcon } from '@lucide/vue'
import { ref, computed, onMounted, watch, onUnmounted, nextTick } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { searchTenants, type TenantInfo } from '@/api/tenant'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import {
  navigateAfterTenantSwitch,
  persistLastActiveTenantPreference,
  stashTenantSwitchToast,
} from '@/utils/tenantSwitch'
import CreateTenantDialog from '@/components/CreateTenantDialog.vue'
import { useRoleLabel } from '@/composables/useRoleLabel'

const { t } = useI18n()
const authStore = useAuthStore()
const { formatRole } = useRoleLabel()

const showDropdown = ref(false)
const searchQuery = ref('')
const tenants = ref<TenantInfo[]>([])
const selectorRef = ref<HTMLElement | null>(null)
const tenantListRef = ref<HTMLElement | null>(null)
const searchInput = ref<InstanceType<typeof InputGroupInput> | null>(null)

// 分页相关
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const searchTimer = ref<number | null>(null)

const selectedTenantId = computed(() => authStore.selectedTenantId)
// home 空间 id 来自 user.tenant_id（注册时分配、永不变）。不要读
// authStore.tenant.id —— 那是当前激活空间，会随 X-Tenant-ID 切换；用它
// 当 home 会让「切回 home」分支错判，详见 useHomeTenant() 注释。
const defaultTenantId = computed(() =>
  authStore.user?.tenant_id ? Number(authStore.user.tenant_id) : null,
)

const currentTenantId = computed(() => {
  return selectedTenantId.value || defaultTenantId.value
})

const currentTenantName = computed(() => {
  if (!currentTenantId.value) return t('tenant.unknown')
  // 首先从当前加载的空间列表中查找
  const tenant = tenants.value.find(t => t.id === currentTenantId.value)
  if (tenant) return tenant.name
  // 如果是选中的空间，使用保存的空间名称
  if (selectedTenantId.value && authStore.selectedTenantName) {
    return authStore.selectedTenantName
  }
  // 最后使用默认空间名称
  return authStore.tenant?.name || t('tenant.unknown')
})

const hasMore = computed(() => {
  return tenants.value.length < total.value
})

const isSelected = (tenantId: number) => {
  return currentTenantId.value === tenantId
}

const toggleDropdown = () => {
  showDropdown.value = !showDropdown.value
  if (showDropdown.value) {
    if (tenants.value.length === 0) {
      loadTenants()
    }
    nextTick(() => {
      ;(searchInput.value?.$el as HTMLInputElement | undefined)?.focus()
    })
  }
}

const closeDropdown = () => {
  showDropdown.value = false
  searchQuery.value = ''
  currentPage.value = 1
  if (searchTimer.value) {
    clearTimeout(searchTimer.value)
    searchTimer.value = null
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  currentPage.value = 1
  tenants.value = []
  total.value = 0
  loadTenants()
}

const selectTenant = (tenantId: number) => {
  // 找到选中的空间信息
  const selectedTenant = tenants.value.find(t => t.id === tenantId)

  // 始终写入 override，让 request.ts 永远附 X-Tenant-ID 覆盖 JWT；不要因为
  // 切到 home 就清空（详见 UserMenu.switchToTenant 同名注释）。服务端持久化
  // 偏好仍然区分对待——切到 home 时清 last_active，让下次干净重登回到 home。
  const switchingToHome = tenantId === defaultTenantId.value
  // 切到 home 时，selectedTenant 可能因为分页 / 搜索没把 home 加载进列表，
  // 退而求其次从 memberships 上挑名字。注意不要回退到 authStore.tenant?.name
  // —— 那是当前激活空间的名字，在 active != home 的会话里就是 peer 的名字。
  const homeNameFallback = switchingToHome
    ? (authStore.memberships ?? []).find((m) => Number(m.tenant_id) === tenantId)?.tenant_name
      || null
    : null
  authStore.setSelectedTenant(tenantId, selectedTenant?.name || homeNameFallback || null)
  closeDropdown()
  const displayName = selectedTenant?.name
    || homeNameFallback
    || `#${tenantId}`
  // Cross-tenant superusers may not have a membership row in the target
  // tenant; in that case skip the role line rather than show a misleading
  // empty/raw value.
  const membership = (authStore.memberships ?? []).find((m) => Number(m.tenant_id) === tenantId)
  const roleLabel = membership ? formatRole(membership.role) : ''
  // Toast 在 reload 后由 App.vue 弹出（直接在这里弹会被 hard reload 干掉）。
  stashTenantSwitchToast({
    name: displayName,
    role: roleLabel || undefined,
    roleEnum: membership?.role || undefined,
  })
  // Persist "last active tenant" preference (switching to home clears
  // it). Fire-and-forget, but race it against the existing 500ms grace
  // window so most writes finish before the hard reload tears the page
  // down. 切换空间后跳转到新空间下安全的入口（详见 tenantSwitch.ts 注释）。
  const persist = persistLastActiveTenantPreference(switchingToHome ? null : tenantId)
  Promise.race([persist, new Promise((r) => setTimeout(r, 500))])
    .finally(() => navigateAfterTenantSwitch())
}

const loadTenants = async (append = false) => {
  if (loading.value) return

  loading.value = true
  try {
    const keyword = searchQuery.value.trim()
    let tenantID: number | undefined = undefined

    // 如果是纯数字，同时作为 tenant_id 和 keyword 搜索
    // 这样既能精确匹配空间ID，也能模糊匹配名称中包含数字的空间
    if (keyword && /^\d+$/.test(keyword)) {
      tenantID = Number(keyword)
    }

    const response = await searchTenants({
      keyword: keyword || undefined,
      tenant_id: tenantID,
      page: currentPage.value,
      page_size: pageSize.value
    })

    if (response.success && response.data) {
      if (append) {
        tenants.value = [...tenants.value, ...response.data.items]
      } else {
        tenants.value = response.data.items
      }
      total.value = response.data.total
      authStore.setAllTenants(tenants.value)
    } else {
      toast.error(response.message || t('tenant.loadTenantsFailed'))
    }
  } catch (error) {
    console.error('Failed to load tenants:', error)
    toast.error(t('tenant.loadTenantsFailed'))
  } finally {
    loading.value = false
  }
}

const handleSearchInput = () => {
  if (searchTimer.value) {
    clearTimeout(searchTimer.value)
  }

  searchTimer.value = window.setTimeout(() => {
    currentPage.value = 1
    tenants.value = []
    total.value = 0
    loadTenants()
  }, 300)
}

const handleScroll = () => {
  if (!tenantListRef.value) return

  const { scrollTop, scrollHeight, clientHeight } = tenantListRef.value
  const isNearBottom = scrollHeight - scrollTop - clientHeight < 50

  if (isNearBottom && hasMore.value && !loading.value) {
    currentPage.value++
    loadTenants(true)
  }
}

// ---- 创建新工作区 ----
// dialog 由共享组件 CreateTenantDialog 渲染，这里只负责打开 / 接收创建结果。
const createDialogVisible = ref(false)

const openCreateDialog = () => {
  closeDropdown()
  if (!authStore.canCreateTenant) {
    toast.info(t('tenant.create.disabled'))
    return
  }
  createDialogVisible.value = true
}

const onTenantCreated = async (newTenant: TenantInfo) => {
  // 把新空间合并进当前列表并切过去。和 selectTenant 走同一条链路：
  // setSelectedTenant + navigateAfterTenantSwitch。后端 X-Tenant-ID 中
  // 间件会查 tenant_members 校验，EnsureOwner 已经在后端写好 owner 行。
  tenants.value = [newTenant, ...tenants.value.filter(t => t.id !== newTenant.id)]
  total.value = total.value + 1
  authStore.setAllTenants(tenants.value)
  await authStore.refreshFromAuthMe()
  authStore.setSelectedTenant(newTenant.id, newTenant.name)
  // Newly-created tenant becomes the user's "last active" so re-login
  // lands here. Race against the existing grace window before reload.
  const persist = persistLastActiveTenantPreference(newTenant.id)
  Promise.race([persist, new Promise((r) => setTimeout(r, 300))])
    .finally(() => navigateAfterTenantSwitch())
}

onMounted(() => {
  // 预加载空间列表
  loadTenants()
})

onUnmounted(() => {
  if (searchTimer.value) {
    clearTimeout(searchTimer.value)
  }
})
</script>

<style scoped>
/* Barre de défilement discrète de la liste des espaces. */
.tenant-list::-webkit-scrollbar {
  width: 4px;
}

.tenant-list::-webkit-scrollbar-track {
  background: transparent;
}

.tenant-list::-webkit-scrollbar-thumb {
  background: var(--secondary);
  border-radius: 2px;
}

.tenant-list::-webkit-scrollbar-thumb:hover {
  background: var(--muted-foreground);
}
</style>
