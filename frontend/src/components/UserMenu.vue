<template>
  <div class="gs-sidebar-footer flex gap-1 px-2 pb-2 pt-1"
    :class="collapsed ? 'flex-col items-center' : 'items-center'">
    <DropdownMenu v-model:open="menuVisible">
      <DropdownMenuTrigger as-child>
        <Button type="button" variant="ghost" data-guide="user-menu" :aria-label="t('sidebarFooter.accountMenu')"
          class="h-auto min-w-0 gap-2.5 rounded-lg text-left font-normal text-sidebar-foreground hover:bg-sidebar-accent hover:text-sidebar-foreground data-[state=open]:bg-sidebar-accent"
          :class="collapsed ? 'size-10 justify-center p-0 has-[>svg]:p-0' : 'flex-1 justify-start px-2 py-1.5 has-[>svg]:px-2'">
          <Avatar class="size-8 shrink-0">
            <AvatarImage v-if="userAvatar" :src="userAvatar" :alt="$t('common.avatar')" />
            <AvatarFallback class="bg-primary text-sm font-medium text-primary-foreground">{{ userInitial }}</AvatarFallback>
          </Avatar>
          <span v-if="!collapsed" class="flex min-w-0 flex-1 flex-col leading-tight">
            <span class="truncate text-sm font-medium">{{ primaryLine }}</span>
            <span class="truncate text-xs text-muted-foreground">{{ secondaryLine }}</span>
          </span>
        </Button>
      </DropdownMenuTrigger>

      <DropdownMenuContent :side="collapsed ? 'right' : 'top'" align="start" :side-offset="8"
        class="w-[min(18rem,calc(100vw-1.5rem))] rounded-xl p-1.5">
        <div class="flex items-center gap-2.5 px-2 py-2">
          <Button type="button" variant="ghost"
            class="h-auto min-w-0 flex-1 justify-start gap-2.5 p-0 text-left font-normal hover:bg-transparent"
            @click="handleQuickNav('userprofile')">
            <Avatar class="size-9 shrink-0">
              <AvatarImage v-if="userAvatar" :src="userAvatar" :alt="$t('common.avatar')" />
              <AvatarFallback class="bg-primary text-sm font-medium text-primary-foreground">{{ userInitial }}</AvatarFallback>
            </Avatar>
            <span class="flex min-w-0 flex-col leading-tight">
              <span class="truncate text-sm font-medium text-foreground">{{ userName }}</span>
              <span v-if="userEmail" class="truncate text-xs text-muted-foreground">{{ userEmail }}</span>
            </span>
          </Button>
          <Button variant="ghost" size="icon" class="size-8 shrink-0 text-muted-foreground"
            :aria-label="$t('newUserGuide.reopen')" :title="$t('newUserGuide.reopen')" @click="reopenGuide">
            <CircleHelp class="size-4" aria-hidden="true" />
          </Button>
        </div>

        <template v-if="!authStore.isLiteMode">
          <DropdownMenuSeparator />
          <DropdownMenuSub v-if="showTenantSwitcher" @update:open="(open: boolean) => open && refreshMemberships()">
            <DropdownMenuSubTrigger class="gap-2.5 py-2">
              <Building2 class="size-4 text-muted-foreground" aria-hidden="true" />
              <span class="flex min-w-0 flex-1 flex-col leading-tight">
                <span class="truncate">{{ activeTenantName || userName }}</span>
                <span v-if="currentRoleLabel" class="truncate text-xs text-muted-foreground">{{ currentRoleLabel }}</span>
              </span>
            </DropdownMenuSubTrigger>
            <DropdownMenuPortal>
              <DropdownMenuSubContent class="w-[min(16rem,calc(100vw-1.5rem))] rounded-xl p-1.5">
                <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">{{ $t('tenant.switcher.menuLabel') }}</DropdownMenuLabel>
                <DropdownMenuItem v-for="m in switchableMemberships" :key="m.tenant_id" class="gap-2.5 py-2"
                  @select="switchToTenant(m)">
                  <span class="flex size-7 shrink-0 items-center justify-center rounded-md text-xs font-semibold"
                    :class="isCurrentTenant(m.tenant_id) ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'">
                    {{ tenantInitial(m) }}
                  </span>
                  <span class="flex min-w-0 flex-1 flex-col leading-tight">
                    <span class="flex items-center gap-1 truncate">
                      {{ tenantDisplayName(m) }}
                      <House v-if="isHomeTenant(m.tenant_id)" class="size-3 text-muted-foreground" :aria-label="$t('tenant.switcher.homeTooltip')" />
                    </span>
                    <span class="truncate text-xs text-muted-foreground">{{ formatRole(m.role) }}</span>
                  </span>
                  <Check v-if="isCurrentTenant(m.tenant_id)" class="size-4 text-primary" aria-hidden="true" />
                </DropdownMenuItem>
                <p v-if="switchableMemberships.length === 0" class="px-2 py-3 text-center text-xs text-muted-foreground">
                  {{ $t('tenant.switcher.empty') }}
                </p>
                <template v-if="authStore.canCreateTenant">
                  <DropdownMenuSeparator />
                  <DropdownMenuItem class="gap-2.5" @select="openCreateTenantDialog">
                    <Plus class="size-4" aria-hidden="true" />
                    {{ $t('tenant.create.action') }}
                  </DropdownMenuItem>
                </template>
              </DropdownMenuSubContent>
            </DropdownMenuPortal>
          </DropdownMenuSub>
          <div v-else-if="activeTenantName" class="flex items-center gap-2.5 px-2 py-2 text-sm">
            <Building2 class="size-4 text-muted-foreground" aria-hidden="true" />
            <span class="flex min-w-0 flex-col leading-tight">
              <span class="truncate">{{ activeTenantName }}</span>
              <span v-if="currentRoleLabel" class="truncate text-xs text-muted-foreground">{{ currentRoleLabel }}</span>
            </span>
          </div>
        </template>

        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem class="gap-2.5" @select="handleQuickNav('general')">
            <UserRound aria-hidden="true" />{{ $t('general.personalSettings') }}
          </DropdownMenuItem>
          <DropdownMenuItem v-if="!authStore.isLiteMode" class="gap-2.5" @select="handleQuickNav('tenant')">
            <SlidersHorizontal aria-hidden="true" />{{ $t('settings.workspaceSettings') }}
          </DropdownMenuItem>
          <DropdownMenuItem v-if="canManageMembers" class="gap-2.5" @select="handleQuickNav('members')">
            <Users aria-hidden="true" />{{ $t('tenantMember.title') }}
          </DropdownMenuItem>
          <DropdownMenuItem v-if="canManageModels" class="gap-2.5" @select="handleQuickNav('models')">
            <Boxes aria-hidden="true" />{{ $t('settings.modelManagement') }}
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem class="gap-2.5" @select="handleSettings">
            <Settings aria-hidden="true" />{{ $t('general.allSettings') }}
          </DropdownMenuItem>
          <!-- Administration système : drapeau is_system_admin (contrôle réel côté serveur). -->
          <DropdownMenuItem v-if="authStore.isSystemAdmin" class="gap-2.5" @select="handleSystemAdmin">
            <Server aria-hidden="true" />{{ $t('settings.navGroups.systemAdministration') }}
          </DropdownMenuItem>
          <DropdownMenuItem class="gap-2.5" @select="openDocs">
            <BookOpen aria-hidden="true" />{{ $t('general.helpAndDocs') }}
            <ExternalLink class="ml-auto size-3.5" aria-hidden="true" />
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <template v-if="!authStore.isLiteMode">
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" class="gap-2.5" @select="handleLogout">
            <LogOut aria-hidden="true" />{{ $t('auth.logout') }}
          </DropdownMenuItem>
        </template>
      </DropdownMenuContent>
    </DropdownMenu>

    <div class="flex shrink-0 items-center gap-0.5" :class="collapsed ? 'flex-col' : ''">
      <Button variant="ghost" size="icon" class="size-8 text-muted-foreground hover:text-foreground"
        :aria-label="themeLabel" :title="themeLabel" @click="toggleTheme">
        <Sun v-if="isDark" class="size-4" aria-hidden="true" />
        <Moon v-else class="size-4" aria-hidden="true" />
      </Button>
      <Button variant="ghost" size="icon" class="size-8"
        :aria-label="languageLabel" :title="languageLabel" @click="toggleLanguage">
        <LocaleFlag :locale="locale" class="h-3 w-[18px] shadow-[0_0_0_1px_var(--border)]" />
      </Button>
      <GlobalInvitationBell v-slot="{ count, open }">
        <Button variant="ghost" size="icon" class="relative size-8 text-muted-foreground hover:text-foreground"
          :class="{ 'bg-sidebar-accent text-foreground': open }"
          :aria-label="t('notifications.title')" :title="t('notifications.title')">
          <Bell class="size-4" aria-hidden="true" />
          <span v-if="count > 0"
            class="absolute -top-0.5 -right-0.5 min-w-4 rounded-full bg-primary px-1 text-center text-[10px] leading-4 font-medium text-primary-foreground">
            {{ count > 99 ? '99+' : count }}
          </span>
        </Button>
      </GlobalInvitationBell>
    </div>

    <CreateTenantDialog v-model:visible="createTenantDialogVisible" @created="onTenantCreated" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Bell, BookOpen, Boxes, Building2, Check, CircleHelp, ExternalLink, House, LogOut, Moon,
  Plus, Server, Settings, SlidersHorizontal, Sun, UserRound, Users,
} from '@lucide/vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuLabel, DropdownMenuPortal,
  DropdownMenuSeparator, DropdownMenuSub, DropdownMenuSubContent, DropdownMenuSubTrigger, DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import LocaleFlag from '@/components/gs/LocaleFlag.vue'
import { useTheme } from '@/composables/useTheme'
import { useRouter } from 'vue-router'
import { useUIStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import { toast } from 'vue-sonner'
import { logout as logoutApi } from '@/api/auth'
import { useI18n } from 'vue-i18n'
import CreateTenantDialog from '@/components/CreateTenantDialog.vue'
import GlobalInvitationBell from '@/components/GlobalInvitationBell.vue'
import {
  navigateAfterTenantSwitch,
  persistLastActiveTenantPreference,
  stashTenantSwitchToast,
} from '@/utils/tenantSwitch'
import type { TenantInfo } from '@/api/tenant'
import { useRoleLabel, useHomeTenant } from '@/composables/useRoleLabel'
import { openNewUserGuide } from '@/config/contextualGuides'
import { SETTINGS_MANAGEMENT_SHORTCUT_MIN_ROLE } from '@/config/settingsAccess'
import { docsUrl } from '@/utils/docsUrl'
import { syncDocumentHtmlLang } from '@/i18n/resolveDefaultLocale'
const { t, locale } = useI18n()

const router = useRouter()
const uiStore = useUIStore()
const authStore = useAuthStore()
const { formatRole } = useRoleLabel()
const { homeTenantId, isHomeTenant } = useHomeTenant()

// 顶部用户卡片展示的空间名 / 当前角色：跟着 tenant 切换器实时变。
// activeTenantName 优先用切换器选中的名字（含 fallback 到 home tenant 名字），
// 单空间用户也能正常显示自己的 home tenant 名。
const activeTenantName = computed(() => {
  return (
    authStore.selectedTenantName ||
    authStore.tenant?.name ||
    ''
  )
})
const currentRoleLabel = computed(() => formatRole(authStore.currentTenantRole))

// 单空间用户（memberships <= 1 且非 superuser）= 永远 home + owner，第三
// 行就是 user-email 信息的重复，没必要占视觉空间；只对多空间 / superuser
// 渲染。Lite 模式下没有 RBAC 概念，统一隐藏。
const showTenantIdentityLine = computed(() => {
  if (authStore.isLiteMode) return false
  if (authStore.canAccessAllTenants) return true
  return (authStore.memberships ?? []).length > 1
})

// 快捷入口使用“管理能力”而不是页面最低可见角色：成员名册和模型列表允许
// viewer 浏览，但头像菜单里的“管理”入口只服务实际能执行管理操作的角色。
const canManageMembers = computed(() =>
  authStore.canAccessAllTenants || authStore.hasRole(SETTINGS_MANAGEMENT_SHORTCUT_MIN_ROLE.members),
)
const canManageModels = computed(() =>
  authStore.canAccessAllTenants ||
  authStore.isSystemAdmin ||
  authStore.hasRole(SETTINGS_MANAGEMENT_SHORTCUT_MIN_ROLE.models),
)
const menuVisible = ref(false)

// 用户信息直接读 auth store：启动时 main.ts 已用 /auth/me 校准过，
// 这里不再各自拉一份，避免首屏两次 /auth/me。
const userInfo = computed(() => ({
  username: authStore.user?.username || t('common.defaultUser'),
  email: authStore.user?.email || 'user@example.com',
  avatar: authStore.user?.avatar || '',
}))

const userName = computed(() => userInfo.value.username)
const userEmail = computed(() => userInfo.value.email)
const userAvatar = computed(() => userInfo.value.avatar)

// 用户名首字母（用于无头像时显示）
const userInitial = computed(() => {
  return userName.value.charAt(0).toUpperCase()
})

// 快捷导航到设置的特定部分
const handleQuickNav = (section: string) => {
  menuVisible.value = false
  uiStore.openSettings()
  router.push({ path: '/platform/settings', query: { section } })
}

// 打开设置
const handleSettings = () => {
  menuVisible.value = false
  uiStore.openSettings()
  router.push('/platform/settings')
}

// Open the platform administration group inside the standard Settings
// modal. Global settings is the group's landing page; task queues, platform
// API keys and the audit log remain available beside it in the settings nav.
const handleSystemAdmin = () => {
  menuVisible.value = false
  uiStore.openSettings('system-global')
  router.push({ path: '/platform/settings', query: { section: 'system-global' } })
}

// Hover-driven submenu controls. A small hide delay tolerates the pointer
// slipping off briefly onto the gap between menu item and submenu pane.
const closeAll = () => {
  menuVisible.value = false
}

// ---------- Create new tenant ----------
// 普通用户在空间子菜单底部点 "+ 创建新工作区" → 弹 CreateTenantDialog →
// 后端写一行 owner 的 tenant_members → 直接切到新空间。复用 switchToTenant
// 同款的 setSelectedTenant + navigateAfterTenantSwitch 链路，避免 token
// 依然指向旧空间带来的 SSE / store 不一致。
const createTenantDialogVisible = ref(false)

const openCreateTenantDialog = () => {
  closeAll()
  if (!authStore.canCreateTenant) {
    toast.info(t('tenant.create.disabled'))
    return
  }
  createTenantDialogVisible.value = true
}

const onTenantCreated = async (newTenant: TenantInfo) => {
  await authStore.refreshFromAuthMe()
  authStore.setSelectedTenant(newTenant.id, newTenant.name)
  const persist = persistLastActiveTenantPreference(newTenant.id)
  Promise.race([persist, new Promise((r) => setTimeout(r, 300))])
    .finally(() => navigateAfterTenantSwitch())
}

// ---------- Tenant switcher submenu ----------
//
// Same hover-driven submenu pattern; data comes from
// authStore.memberships (refreshed from /auth/me when the submenu opens and
// after membership-changing actions). PR 4 of #1303 relaxed the X-Tenant-ID
// gate in middleware/auth.go to accept active membership rows, so flipping
// authStore.selectedTenantId here is enough — the next page reload re-issues
// every request with the new header and the server resolves the role server-side.
type Membership = {
  tenant_id: number
  tenant_name?: string
  role: string
}

// switchableMemberships is the curated list shown in the dropdown. We keep
// the active tenant in there (with a "Current" badge) so the user has a
// single place to glance at "where am I right now"; clicking the current
// row is a no-op (handled in switchToTenant).
const switchableMemberships = computed<Membership[]>(() => {
  return authStore.memberships ?? []
})

// Rendered whenever the user has at least one membership — even single-
// tenant users need this submenu to discover the "create new workspace"
// entry at the bottom. Multi-tenant users additionally use it to switch
// between memberships. Cross-tenant superusers keep using the sidebar
// TenantSelector for the "any tenant in the system" case, so we don't
// double-show that here.
const showTenantSwitcher = computed(() => {
  return switchableMemberships.value.length >= 1
})

const isCurrentTenant = (id: number) => {
  const active = authStore.effectiveTenantId
  return active != null && Number(active) === Number(id)
}

const tenantDisplayName = (m: Membership) =>
  m.tenant_name && m.tenant_name.trim() !== '' ? m.tenant_name : `#${m.tenant_id}`

const tenantInitial = (m: Membership) => {
  const name = tenantDisplayName(m).trim()
  return (name.charAt(0) || '?').toUpperCase()
}

const switchToTenant = (m: Membership) => {
  if (isCurrentTenant(m.tenant_id)) {
    closeAll()
    return
  }
  // 始终把激活空间写进 selectedTenantId，让 request.ts 永远附 X-Tenant-ID。
  // 历史实现里「切回 home 就清 override」会让请求落回 JWT 编码的空间，
  // 而 JWT 在 last_active != home 的会话里恰好是 peer 空间（见
  // userService.resolveLoginTenantID），结果切回 home 反而原地不动。
  // 服务端持久化偏好仍然按 home/peer 区分：home 时清空 last_active，
  // 让下次干净重登能正确回到 home。
  const home = homeTenantId.value
  const switchingToHome = home !== null && home === m.tenant_id
  authStore.setSelectedTenant(m.tenant_id, tenantDisplayName(m))
  closeAll()
  // Toast 在 reload 后由 App.vue 弹出（直接在这里弹会被 hard reload 干掉）。
  stashTenantSwitchToast({
    name: tenantDisplayName(m),
    role: formatRole(m.role) || undefined,
    roleEnum: m.role || undefined,
  })
  // Persist "last active tenant" preference (switching to home clears
  // it). Hard reload so every cached store / open SSE stream / in-flight
  // request gets re-keyed under the new tenant; navigateAfterTenantSwitch
  // redirects to the platform home so tenant-scoped resource paths don't
  // white-screen. Race the persist against the existing 400ms grace
  // window so most writes complete before the page tears down.
  const persist = persistLastActiveTenantPreference(switchingToHome ? null : m.tenant_id)
  Promise.race([persist, new Promise((r) => setTimeout(r, 400))])
    .finally(() => navigateAfterTenantSwitch())
}

let lastMembershipRefresh = 0
const MEMBERSHIP_REFRESH_MS = 2000

// La liste des espaces est rafraîchie (au plus toutes les 2 s) quand le sous-menu s'ouvre.
const refreshMemberships = () => {
  const now = Date.now()
  if (now - lastMembershipRefresh < MEMBERSHIP_REFRESH_MS) return
  lastMembershipRefresh = now
  void authStore.refreshFromAuthMe()
}

const collapsed = computed(() => uiStore.sidebarCollapsed)

// Ligne du bouton : espace + rôle quand l'utilisateur en a plusieurs, sinon nom + e-mail.
const primaryLine = computed(() => (showTenantIdentityLine.value ? activeTenantName.value || userName.value : userName.value))
const secondaryLine = computed(() => {
  if (!showTenantIdentityLine.value) return userEmail.value
  return [userName.value !== activeTenantName.value ? userName.value : '', currentRoleLabel.value].filter(Boolean).join(' · ')
})

// Mode clair / sombre (préférence personnelle ; les couleurs restent celles du thème de l'espace).
const { isDark, setTheme } = useTheme()
const themeLabel = computed(() => t(isDark.value ? 'sidebarFooter.lightMode' : 'sidebarFooter.darkMode'))
const toggleTheme = () => { setTheme(isDark.value ? 'light' : 'dark') }

// Langue : français ⇄ anglais, même réglage que Paramètres > Général.
const isFrench = computed(() => String(locale.value).startsWith('fr'))
const languageLabel = computed(() => t(isFrench.value ? 'sidebarFooter.switchToEnglish' : 'sidebarFooter.switchToFrench'))
const toggleLanguage = () => {
  const next = isFrench.value ? 'en-US' : 'fr-FR'
  locale.value = next
  try { localStorage.setItem('locale', next) } catch { /* stockage indisponible */ }
  syncDocumentHtmlLang(next)
  toast.success(t('sidebarFooter.languageChanged', { name: next === 'fr-FR' ? 'Français' : 'English' }))
}

const reopenGuide = () => {
  menuVisible.value = false
  openNewUserGuide()
}

const openDocs = () => {
  menuVisible.value = false
  window.open(docsUrl('home'), '_blank')
}

// 注销
const handleLogout = async () => {
  menuVisible.value = false

  try {
    // 调用后端API注销
    await logoutApi()
  } catch (error) {
    // 即使API调用失败，也继续执行本地清理
    console.error('注销API调用失败:', error)
  }

  // 清理所有状态和本地存储
  authStore.logout()

  toast.success(t('auth.logout'))

  // 跳转到登录页
  router.push('/login')
}

// 校准用户信息：本次会话已经用 /auth/me 校准过（main.ts 启动、登录流程）
// 就直接复用 store；只有自动初始化等没走过 /auth/me 的路径才会真的发请求。
// 落库逻辑（user / tenant / memberships / capabilities）统一在 auth store 里，
// 这里不再手写一份字段拷贝。
const loadUserInfo = async () => {
  try {
    await authStore.ensureAuthMe()
  } catch (error) {
    console.error('Failed to load user info:', error)
  }
}

onMounted(() => {
  loadUserInfo()
})
</script>
