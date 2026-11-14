<template>
  <div class="gs-ui flex w-full min-w-0 max-w-3xl flex-col gap-6">
    <div class="flex flex-col gap-1">
      <h2 class="text-xl font-semibold text-foreground">{{ $t('userProfile.title') }}</h2>
      <p class="text-sm text-muted-foreground">{{ $t('userProfile.description') }}</p>
    </div>

    <div v-if="loading" class="flex items-center justify-center gap-3 py-10 text-sm text-muted-foreground">
      <Spinner />
      <span>{{ $t('tenant.loadingInfo') }}</span>
    </div>

    <Alert v-else-if="error" variant="destructive">
      <CircleAlertIcon />
      <AlertDescription>
        {{ error }}
        <div class="mt-2"><Button size="sm" @click="loadInfo">{{ $t('tenant.retry') }}</Button></div>
      </AlertDescription>
    </Alert>

    <template v-else>
      <!-- Identity: who this account is, at a glance. -->
      <Card class="gap-0 py-5">
        <CardContent class="flex min-w-0 items-center gap-4 px-5">
          <Avatar class="size-16 shrink-0 rounded-full border bg-muted sm:size-20">
            <AvatarImage v-if="authStore.user?.avatar" :src="authStore.user.avatar" :alt="$t('common.avatar')" class="object-cover" />
            <AvatarFallback class="bg-muted text-lg font-semibold text-muted-foreground">{{ initials }}</AvatarFallback>
          </Avatar>
          <div class="flex min-w-0 flex-1 flex-col gap-1">
            <p class="truncate text-lg font-semibold text-foreground">
              {{ displayName }}
            </p>
            <p v-if="roleLine" class="truncate text-sm text-foreground/80">{{ roleLine }}</p>
            <p class="flex min-w-0 items-center gap-1.5 text-sm text-muted-foreground">
              <MailIcon class="size-3.5 shrink-0" /><span class="truncate">{{ userInfo?.email || '—' }}</span>
            </p>
            <div class="mt-1 flex flex-wrap gap-1.5">
              <Badge v-if="currentRole" variant="info">{{ roleLabel(currentRole) }} · {{ authStore.currentTenantName || '—' }}</Badge>
              <Badge v-if="userInfo?.is_system_admin" variant="warning"><ShieldCheckIcon />{{ $t('userProfile.page.systemAdmin') }}</Badge>
              <Badge variant="outline">
                <KeyRoundIcon />{{ oidcOnlyLogin ? $t('userProfile.page.loginSso') : $t('userProfile.page.loginPassword') }}
              </Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Photo -->
      <Card>
        <CardHeader>
          <CardTitle>{{ $t('userProfile.page.photo.title') }}</CardTitle>
          <CardDescription>{{ $t('userProfile.page.photo.desc') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <AvatarPicker :name="profileForm.full_name" hide-avatar />
        </CardContent>
      </Card>

      <!-- Personal information, editable. -->
      <Card>
        <CardHeader>
          <CardTitle>{{ $t('userProfile.page.personal.title') }}</CardTitle>
          <CardDescription>{{ $t('userProfile.page.personal.desc') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <form class="grid gap-4 sm:grid-cols-2" novalidate @submit.prevent="saveProfile">
            <Field v-for="f in SHORT_FIELDS" :key="f.key" :data-invalid="!!profileErrors[f.key] || undefined">
              <FieldLabel :for="`profile-${f.key}`">{{ $t(`userProfile.page.personal.${f.label}`) }}</FieldLabel>
              <Input
                :id="`profile-${f.key}`"
                v-model="profileForm[f.key]"
                :type="f.key === 'phone' ? 'tel' : 'text'"
                :autocomplete="f.autocomplete"
                :placeholder="$t(`userProfile.page.personal.${f.label}Placeholder`)"
                :disabled="profileSaving"
                :aria-invalid="!!profileErrors[f.key] || undefined"
              />
              <FieldError v-if="profileErrors[f.key]">{{ profileErrors[f.key] }}</FieldError>
            </Field>
            <Field class="sm:col-span-2" :data-invalid="!!profileErrors.bio || undefined">
              <FieldLabel for="profile-bio">{{ $t('userProfile.page.personal.bio') }}</FieldLabel>
              <Textarea
                id="profile-bio"
                v-model="profileForm.bio"
                rows="4"
                :placeholder="$t('userProfile.page.personal.bioPlaceholder')"
                :disabled="profileSaving"
                :aria-invalid="!!profileErrors.bio || undefined"
              />
              <FieldDescription class="text-right tabular-nums">{{ profileForm.bio.length }} / {{ MAX_BIO }}</FieldDescription>
              <FieldError v-if="profileErrors.bio">{{ profileErrors.bio }}</FieldError>
            </Field>
            <div class="flex flex-wrap justify-end gap-2 sm:col-span-2">
              <Button type="button" variant="ghost" :disabled="!profileDirty || profileSaving" @click="resetProfileForm">
                {{ $t('userProfile.page.personal.cancel') }}
              </Button>
              <Button type="submit" :disabled="!profileDirty || profileSaving">
                <Spinner v-if="profileSaving" />{{ $t('userProfile.page.personal.save') }}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>

      <!-- Account details, read only. -->
      <Card>
        <CardHeader>
          <CardTitle>{{ $t('userProfile.page.account.title') }}</CardTitle>
          <CardDescription>{{ $t('userProfile.page.account.desc') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <dl class="divide-y text-sm">
            <div class="flex flex-col gap-1 py-3 first:pt-0 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
              <dt class="text-muted-foreground">{{ $t('tenant.api.userIdLabel') }}</dt>
              <dd class="flex min-w-0 items-center gap-1">
                <code class="truncate rounded bg-muted px-1.5 py-0.5 font-mono text-xs">{{ userInfo?.id || '—' }}</code>
                <Button v-if="userInfo?.id" variant="ghost" size="icon-sm" :aria-label="$t('userProfile.page.account.copy')" :title="$t('userProfile.page.account.copy')" @click="copyId">
                  <CopyIcon />
                </Button>
              </dd>
            </div>
            <div v-for="row in accountRows" :key="row.label" class="flex flex-col gap-1 py-3 last:pb-0 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
              <dt class="text-muted-foreground">{{ row.label }}</dt>
              <dd class="min-w-0 break-words text-foreground sm:text-right">{{ row.value }}</dd>
            </div>
          </dl>
        </CardContent>
      </Card>

      <!-- Workspaces the user belongs to. -->
      <Card>
        <CardHeader>
          <CardTitle>{{ $t('userProfile.page.workspaces.title') }}</CardTitle>
          <CardDescription>{{ $t('userProfile.page.workspaces.desc') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <p v-if="!memberships.length" class="text-sm text-muted-foreground">{{ $t('userProfile.page.workspaces.empty') }}</p>
          <ul v-else class="divide-y text-sm">
            <li v-for="m in memberships" :key="m.tenant_id" class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2 py-3 first:pt-0 last:pb-0">
              <span class="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground"><BuildingIcon class="size-4" /></span>
              <span class="min-w-0 flex-1 break-words font-medium text-foreground">{{ m.tenant_name || `#${m.tenant_id}` }}</span>
              <Badge v-if="String(m.tenant_id) === String(authStore.currentTenantId)" variant="success">{{ $t('userProfile.page.workspaces.current') }}</Badge>
              <Badge variant="secondary">{{ roleLabel(m.role) }}</Badge>
            </li>
          </ul>
        </CardContent>
      </Card>

      <!-- Security -->
      <Card>
        <CardHeader>
          <CardTitle>{{ $t('userProfile.page.security.title') }}</CardTitle>
          <CardDescription>{{ $t('userProfile.page.security.desc') }}</CardDescription>
        </CardHeader>
        <CardContent class="flex flex-col divide-y text-sm">
          <div class="flex flex-col gap-1 pb-3 sm:flex-row sm:items-center sm:justify-between">
            <span class="text-muted-foreground">{{ $t('userProfile.page.security.loginMethod') }}</span>
            <span class="text-foreground">{{ oidcOnlyLogin ? $t('userProfile.page.loginSso') : $t('userProfile.page.loginPassword') }}</span>
          </div>
          <div class="flex flex-col gap-3 pt-3 sm:flex-row sm:items-center sm:justify-between">
            <div class="flex min-w-0 flex-col gap-0.5">
              <span class="text-muted-foreground">{{ $t('userProfile.page.security.password') }}</span>
              <span class="text-xs text-muted-foreground">
                {{ oidcOnlyLogin ? $t('userProfile.changePassword.oidcOnlyDescription') : $t('userProfile.changePassword.description') }}
              </span>
            </div>
            <Button v-if="!oidcOnlyLogin" variant="outline" size="sm" class="shrink-0 self-start sm:self-center" @click="passwordPopupVisible = true">
              <LockKeyholeIcon />{{ $t('userProfile.changePassword.label') }}
            </Button>
          </div>
        </CardContent>
      </Card>
    </template>

    <Dialog v-model:open="passwordPopupVisible">
      <DialogContent class="gs-ui sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ $t('userProfile.changePassword.label') }}</DialogTitle>
          <DialogDescription>{{ $t('userProfile.changePassword.description') }}</DialogDescription>
        </DialogHeader>
        <form class="flex flex-col gap-4" novalidate @submit.prevent="submitPasswordChange">
          <Field :data-invalid="!!passwordErrors.oldPassword || undefined">
            <FieldLabel for="pwd-oldPassword">{{ $t('userProfile.changePassword.currentLabel') }}</FieldLabel>
            <Input id="pwd-oldPassword" v-model="passwordForm.oldPassword" type="password" autocomplete="current-password" :disabled="passwordSubmitting"
              :placeholder="$t('userProfile.changePassword.currentPlaceholder')" :aria-invalid="!!passwordErrors.oldPassword || undefined" />
            <FieldError v-if="passwordErrors.oldPassword">{{ passwordErrors.oldPassword }}</FieldError>
          </Field>
          <Field :data-invalid="!!passwordErrors.newPassword || undefined">
            <FieldLabel for="pwd-newPassword">{{ $t('userProfile.changePassword.newLabel') }}</FieldLabel>
            <Input id="pwd-newPassword" v-model="passwordForm.newPassword" type="password" autocomplete="new-password" :disabled="passwordSubmitting"
              :placeholder="$t('userProfile.changePassword.newPlaceholder')" :aria-invalid="!!passwordErrors.newPassword || undefined" />
            <FieldError v-if="passwordErrors.newPassword">{{ passwordErrors.newPassword }}</FieldError>
          </Field>
          <Field :data-invalid="!!passwordErrors.confirmPassword || undefined">
            <FieldLabel for="pwd-confirmPassword">{{ $t('userProfile.changePassword.confirmLabel') }}</FieldLabel>
            <Input id="pwd-confirmPassword" v-model="passwordForm.confirmPassword" type="password" autocomplete="new-password" :disabled="passwordSubmitting"
              :placeholder="$t('userProfile.changePassword.confirmPlaceholder')" :aria-invalid="!!passwordErrors.confirmPassword || undefined" />
            <FieldError v-if="passwordErrors.confirmPassword">{{ passwordErrors.confirmPassword }}</FieldError>
          </Field>
          <DialogFooter>
            <Button type="button" variant="outline" :disabled="passwordSubmitting" @click="closePasswordPopup">{{ $t('common.cancel') }}</Button>
            <Button type="submit" :disabled="passwordSubmitting"><Spinner v-if="passwordSubmitting" />{{ $t('userProfile.changePassword.submit') }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { toast } from 'vue-sonner'
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  BuildingIcon, CircleAlertIcon, CopyIcon, KeyRoundIcon, LockKeyholeIcon, MailIcon, ShieldCheckIcon,
} from '@lucide/vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { validateForm, type FieldRule } from '@/lib/formRules'
import {
  getCurrentUser,
  getAuthConfig,
  changePassword,
  updateMyPreferences,
  logout as logoutApi,
  type MembershipInfo,
  type UserInfo,
  type UserProfileInfo,
} from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import AvatarPicker from '@/components/AvatarPicker.vue'
import { newPasswordRules } from '@/utils/passwordPolicy'

type ProfileKey = keyof Required<UserProfileInfo>

// Same caps as the server (types.MaxProfileFieldLength / MaxProfileBioLength).
const MAX_FIELD = 120
const MAX_BIO = 1000
const SHORT_FIELDS: { key: Exclude<ProfileKey, 'bio'>; label: string; autocomplete: string }[] = [
  { key: 'full_name', label: 'fullName', autocomplete: 'name' },
  { key: 'job_title', label: 'jobTitle', autocomplete: 'organization-title' },
  { key: 'department', label: 'department', autocomplete: 'off' },
  { key: 'phone', label: 'phone', autocomplete: 'tel' },
]

const { t, locale } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

const userInfo = ref<UserInfo | null>(null)
const memberships = ref<MembershipInfo[]>([])
const complexPasswordEnabled = ref(false)
const loading = ref(true)
const error = ref('')

// ---- Personal information ----
const emptyProfile = (): Record<ProfileKey, string> => ({ full_name: '', job_title: '', department: '', phone: '', bio: '' })
const savedProfile = ref(emptyProfile())
const profileForm = reactive(emptyProfile())
const profileErrors = ref<Partial<Record<ProfileKey, string>>>({})
const profileSaving = ref(false)

const profileDirty = computed(() =>
  (Object.keys(profileForm) as ProfileKey[]).some((k) => profileForm[k].trim() !== savedProfile.value[k]),
)

function applyProfile(p: UserProfileInfo | null | undefined) {
  const next = emptyProfile()
  for (const k of Object.keys(next) as ProfileKey[]) next[k] = (p?.[k] || '').trim()
  savedProfile.value = next
  Object.assign(profileForm, next)
  profileErrors.value = {}
}

function resetProfileForm() {
  Object.assign(profileForm, savedProfile.value)
  profileErrors.value = {}
}

async function saveProfile() {
  if (profileSaving.value || !profileDirty.value) return
  const errors: Partial<Record<ProfileKey, string>> = {}
  for (const k of Object.keys(profileForm) as ProfileKey[]) {
    const max = k === 'bio' ? MAX_BIO : MAX_FIELD
    if ([...profileForm[k].trim()].length > max) errors[k] = t('userProfile.page.personal.tooLong', { max })
  }
  profileErrors.value = errors
  if (Object.keys(errors).length) return

  profileSaving.value = true
  const profile: UserProfileInfo = {}
  for (const k of Object.keys(profileForm) as ProfileKey[]) profile[k] = profileForm[k].trim()
  const res = await updateMyPreferences({ profile })
  profileSaving.value = false
  if (!res.success) {
    toast.error(res.message || t('userProfile.page.personal.failed'))
    return
  }
  applyProfile(res.data?.profile)
  if (userInfo.value) userInfo.value = { ...userInfo.value, preferences: { ...userInfo.value.preferences, profile: res.data?.profile ?? null } }
  if (authStore.user) authStore.setUser({ ...authStore.user, preferences: { ...authStore.user.preferences, profile: res.data?.profile ?? null } })
  toast.success(t('userProfile.page.personal.saved'))
}

// ---- Identity ----
const displayName = computed(() => savedProfile.value.full_name || userInfo.value?.username || t('userProfile.page.noName'))
const roleLine = computed(() => [savedProfile.value.job_title, savedProfile.value.department].filter(Boolean).join(' · '))
const initials = computed(() => {
  const source = (savedProfile.value.full_name || userInfo.value?.username || userInfo.value?.email || '?').trim()
  const words = source.split(/[\s@._-]+/).filter(Boolean)
  return ((words[0]?.[0] || '?') + (words[1]?.[0] || '')).toUpperCase()
})
const currentRole = computed(() => authStore.currentTenantRole)
const roleLabel = (role: string) => {
  const key = `tenantMember.role.${role}`
  const label = t(key)
  return label === key ? role : label
}

const accountRows = computed(() => [
  { label: t('tenant.api.usernameLabel'), value: userInfo.value?.username || '—' },
  { label: t('tenant.api.emailLabel'), value: userInfo.value?.email || '—' },
  { label: t('tenant.api.createdAtLabel'), value: formatDate(userInfo.value?.created_at) },
  { label: t('userProfile.page.account.updatedAt'), value: formatDate(userInfo.value?.updated_at) },
])

async function copyId() {
  const id = userInfo.value?.id
  if (!id) return
  try {
    await navigator.clipboard.writeText(id)
    toast.success(t('userProfile.page.account.copied'))
  } catch {
    toast.info(id)
  }
}

const formatDate = (dateStr: string | undefined) => {
  if (!dateStr) return t('tenant.unknown')
  try {
    return new Intl.DateTimeFormat(locale.value || 'fr-FR', {
      year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit',
    }).format(new Date(dateStr))
  } catch {
    return t('tenant.formatError')
  }
}

const loadInfo = async () => {
  try {
    loading.value = true
    error.value = ''
    const resp = await getCurrentUser()
    if (resp.success && resp.data) {
      userInfo.value = resp.data.user
      memberships.value = resp.data.memberships || []
      applyProfile(resp.data.user?.preferences?.profile)
    } else {
      error.value = resp.message || t('tenant.messages.fetchFailed')
    }
  } catch (err: any) {
    error.value = err?.message || t('tenant.messages.networkError')
  } finally {
    loading.value = false
  }
}

// ---- Password ----
const oidcOnlyLogin = computed(() => userInfo.value?.preferences?.oidc_only_login === true)

const passwordPopupVisible = ref(false)
const passwordErrors = ref<Record<string, string>>({})
const passwordSubmitting = ref(false)
const passwordForm = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })

// A corrected field loses its error.
watch(() => ({ ...passwordForm }), (now, before) => {
  for (const key of Object.keys(now) as (keyof typeof now)[]) {
    if (now[key] !== before?.[key] && passwordErrors.value[key]) {
      const { [key]: _gone, ...rest } = passwordErrors.value
      passwordErrors.value = rest
    }
  }
})

const loadPasswordPolicy = async () => {
  try {
    const resp = await getAuthConfig()
    complexPasswordEnabled.value = !!resp.complex_password_enabled
  } catch {
    complexPasswordEnabled.value = false
  }
}

watch(passwordPopupVisible, (open) => {
  resetPasswordForm()
  if (open) void loadPasswordPolicy()
})

const passwordRules = computed<Record<string, FieldRule[]>>(() => ({
  oldPassword: [{ required: true, message: t('userProfile.changePassword.currentRequired'), type: 'error' }],
  newPassword: newPasswordRules(t, complexPasswordEnabled.value, [
    {
      validator: (val: string) => val !== passwordForm.oldPassword,
      message: t('userProfile.changePassword.sameAsCurrent'),
      type: 'error',
    },
  ]),
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), type: 'error' },
    {
      validator: (val: string) => val === passwordForm.newPassword,
      message: t('auth.passwordMismatch'),
      type: 'error',
      trigger: 'blur',
    },
  ],
}))

const resetPasswordForm = () => {
  passwordForm.oldPassword = ''
  passwordForm.newPassword = ''
  passwordForm.confirmPassword = ''
  passwordErrors.value = {}
}

const closePasswordPopup = () => {
  if (passwordSubmitting.value) return
  passwordPopupVisible.value = false
}

const submitPasswordChange = async () => {
  if (passwordSubmitting.value) return
  passwordErrors.value = await validateForm(passwordForm, passwordRules.value)
  if (Object.keys(passwordErrors.value).length) return

  passwordSubmitting.value = true
  try {
    const resp = await changePassword({
      old_password: passwordForm.oldPassword,
      new_password: passwordForm.newPassword,
    })
    if (!resp.success) {
      toast.error(resp.message || t('userProfile.changePassword.failed'))
      return
    }
    passwordPopupVisible.value = false
    toast.success(t('userProfile.changePassword.success'))
    // The backend revokes every session on success: log out here too and sign in again.
    try {
      await logoutApi()
    } catch {
      /* local cleanup still proceeds */
    }
    authStore.logout()
    router.push('/login')
  } catch (err: any) {
    toast.error(err?.message || t('userProfile.changePassword.failed'))
  } finally {
    passwordSubmitting.value = false
  }
}

onMounted(loadInfo)
</script>
