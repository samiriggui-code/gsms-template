<template>
  <!-- Connexion GsKnora (shadcn-vue). Desktop : vitrine à gauche, formulaire à droite.
       Mobile : formulaire seul, en premier, sous l'en-tête. -->
  <div class="login-layout gs-ui bg-background text-foreground grid min-h-full lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
    <!-- Vitrine (desktop uniquement) -->
    <aside class="login-showcase relative hidden overflow-hidden lg:flex lg:flex-col gap-10 p-10 xl:p-14 text-white">
      <a :href="landingSiteUrl" target="_blank" rel="noopener noreferrer" class="relative z-10 w-fit"
        :title="$t('common.website')">
        <BrandLogo tone="inverse" class="h-14 w-28" />
      </a>
      <div class="relative z-10 mt-auto flex flex-col gap-5 max-w-xl">
        <h1 class="text-3xl font-semibold leading-tight tracking-tight text-balance xl:text-4xl">
          {{ $t('platform.subtitle') }}
        </h1>
        <p class="text-base leading-relaxed text-white/80">{{ $t('platform.description') }}</p>
        <div class="flex flex-wrap gap-2">
          <span v-for="tag in ['rag', 'agent', 'wiki', 'hybridSearch']" :key="tag"
            class="rounded-full border border-white/25 bg-white/10 px-3 py-1 text-sm backdrop-blur">
            {{ $t(`platform.${tag}`) }}
          </span>
        </div>
      </div>
      <div class="relative z-10 mb-auto flex flex-col gap-3">
        <Carousel class="w-full max-w-xl" :opts="{ loop: true }" @init-api="onCarouselInit">
          <CarouselContent>
            <CarouselItem v-for="(slide, index) in slides" :key="index">
              <div class="overflow-hidden rounded-xl bg-white shadow-2xl ring-1 ring-white/20">
                <img :src="slide.image" :alt="slide.title" class="block aspect-[16/10] w-full object-cover" />
              </div>
            </CarouselItem>
          </CarouselContent>
        </Carousel>
        <div class="flex gap-2" role="tablist">
          <Button v-for="(slide, index) in slides" :key="index" type="button" variant="ghost" size="xs" role="tab"
            :aria-selected="activeSlide === index" :aria-label="slide.title"
            class="h-1.5 min-w-0 rounded-full p-0 transition-all"
            :class="activeSlide === index ? 'w-6 bg-white hover:bg-white' : 'w-1.5 bg-white/40 hover:bg-white/70'"
            @click="carouselApi?.scrollTo(index)" />
        </div>
      </div>
    </aside>

    <!-- Formulaire -->
    <main class="form-section flex min-h-full flex-col">
      <header class="flex items-center gap-3 px-4 py-4 sm:px-6">
        <a :href="landingSiteUrl" target="_blank" rel="noopener noreferrer" class="lg:hidden"
          :title="$t('common.website')">
          <BrandLogo class="h-10 w-20" />
        </a>
        <div class="header-links ml-auto flex items-center gap-1">
          <Button as="a" variant="ghost" size="sm" :href="landingSiteUrl" target="_blank" rel="noopener noreferrer"
            :title="$t('common.website')">
            <GlobeIcon />
            <span class="link-text max-sm:hidden">{{ $t('common.website') }}</span>
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="sm" :title="currentLangOption?.label">
                <span aria-hidden="true">{{ currentLangOption?.flag }}</span>
                <span class="link-text">{{ currentLangOption?.shortLabel }}</span>
                <ChevronDownIcon class="opacity-60" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="min-w-40">
              <DropdownMenuRadioGroup :model-value="currentLanguage" @update:model-value="(v) => selectLanguage(String(v))">
                <DropdownMenuRadioItem v-for="lang in languageOptions" :key="lang.value" :value="lang.value">
                  <span aria-hidden="true">{{ lang.flag }}</span>{{ lang.label }}
                </DropdownMenuRadioItem>
              </DropdownMenuRadioGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>

      <div class="flex flex-1 items-center justify-center px-4 pb-10 sm:px-6">
        <div class="flex w-full max-w-sm flex-col gap-6">
          <!-- Invitation -->
          <Alert v-if="inviteLookup">
            <LinkIcon />
            <AlertTitle>{{ $t('inviteRegister.bannerTitle', { tenant: inviteLookup.tenant_name || '' }) }}</AlertTitle>
            <AlertDescription>
              {{ isRegisterMode ? $t('inviteRegister.bannerHint') : $t('inviteRegister.bannerHintLogin') }}
            </AlertDescription>
          </Alert>
          <Alert v-else-if="inviteLookupError" variant="destructive">
            <AlertDescription>{{ inviteLookupError }}</AlertDescription>
          </Alert>

          <!-- Connexion -->
          <Card v-if="!isRegisterMode" class="form-card">
            <CardHeader class="text-center">
              <CardTitle class="text-2xl">{{ $t('auth.login') }}</CardTitle>
              <CardDescription>{{ $t('auth.subtitle') }}</CardDescription>
            </CardHeader>
            <CardContent>
              <div v-if="devLogin" class="mb-4 flex flex-wrap items-center gap-2 rounded-md border border-dashed p-2 text-xs">
                <strong>Accès de dev</strong>
                <code>{{ devLogin.email }}</code>
                <code>{{ devLogin.password }}</code>
                <Button variant="outline" size="sm" class="ml-auto" @click="fillDevLogin">Remplir</Button>
              </div>
              <form novalidate @submit.prevent="handleLogin">
                <FieldGroup>
                  <template v-if="oidcEnabled">
                    <Field>
                      <Button type="button" variant="outline" :disabled="loading || oidcLoading" @click="handleOIDCLogin">
                        <Loader2Icon v-if="oidcLoading" class="animate-spin" />
                        {{ oidcLoading ? $t('auth.redirectingToOIDC') : oidcLoginText }}
                      </Button>
                    </Field>
                    <FieldSeparator class="*:data-[slot=field-separator-content]:bg-card">
                      {{ $t('auth.orContinueWith') }}
                    </FieldSeparator>
                  </template>
                  <Field :data-invalid="!!loginErrors.email || undefined">
                    <FieldLabel for="login-email">{{ $t('auth.email') }}</FieldLabel>
                    <Input id="login-email" v-model="formData.email" type="email" inputmode="email"
                      autocomplete="email" :placeholder="$t('auth.emailPlaceholder')" :disabled="loading"
                      :aria-invalid="!!loginErrors.email || undefined" class="h-10" />
                    <FieldError v-if="loginErrors.email">{{ loginErrors.email }}</FieldError>
                  </Field>
                  <Field :data-invalid="!!loginErrors.password || undefined">
                    <FieldLabel for="login-password">{{ $t('auth.password') }}</FieldLabel>
                    <InputGroup class="h-10">
                      <InputGroupInput id="login-password" v-model="formData.password"
                        :type="showPassword ? 'text' : 'password'" autocomplete="current-password"
                        :placeholder="$t('auth.passwordPlaceholder')" :disabled="loading"
                        :aria-invalid="!!loginErrors.password || undefined" />
                      <InputGroupAddon align="inline-end">
                        <InputGroupButton size="icon-xs" :aria-label="$t('auth.password')"
                          :aria-pressed="showPassword" @click="showPassword = !showPassword">
                          <EyeOffIcon v-if="showPassword" />
                          <EyeIcon v-else />
                        </InputGroupButton>
                      </InputGroupAddon>
                    </InputGroup>
                    <FieldError v-if="loginErrors.password">{{ loginErrors.password }}</FieldError>
                  </Field>
                  <Field>
                    <Button type="submit" size="lg" class="submit-button" :disabled="loading">
                      <Loader2Icon v-if="loading" class="animate-spin" />
                      {{ loading ? $t('auth.loggingIn') : $t('auth.login') }}
                    </Button>
                  </Field>
                  <template v-if="registrationEnabled">
                    <FieldSeparator class="*:data-[slot=field-separator-content]:bg-card">
                      {{ $t('auth.firstTime') }}
                    </FieldSeparator>
                    <Field>
                      <Button type="button" variant="outline" size="lg" :disabled="loading" @click="toggleMode">
                        {{ $t('auth.createAccount') }}
                        <ArrowRightIcon />
                      </Button>
                    </Field>
                  </template>
                </FieldGroup>
              </form>
            </CardContent>
          </Card>

          <!-- Inscription (uniquement si autorisée pour ce mode et cette invitation) -->
          <Card v-if="isRegisterMode && registrationEnabled" class="form-card">
            <CardHeader class="text-center">
              <CardTitle class="text-2xl">{{ $t('auth.createAccount') }}</CardTitle>
              <CardDescription>{{ $t('auth.registerSubtitle') }}</CardDescription>
            </CardHeader>
            <CardContent>
              <form novalidate @submit.prevent="handleRegister">
                <FieldGroup>
                  <Field v-for="f in registerFields" :key="f.name" :data-invalid="!!registerErrors[f.name] || undefined">
                    <FieldLabel :for="`register-${f.name}`">{{ $t(f.label) }}</FieldLabel>
                    <Input :id="`register-${f.name}`" v-model="registerData[f.name]" :type="f.type"
                      :autocomplete="f.autocomplete" :placeholder="$t(f.placeholder)" :disabled="loading"
                      :aria-invalid="!!registerErrors[f.name] || undefined" class="h-10" />
                    <FieldError v-if="registerErrors[f.name]">{{ registerErrors[f.name] }}</FieldError>
                  </Field>
                  <Field>
                    <Button type="submit" size="lg" class="submit-button" :disabled="loading">
                      <Loader2Icon v-if="loading" class="animate-spin" />
                      {{ loading ? $t('auth.registering') : $t('auth.register') }}
                    </Button>
                  </Field>
                  <p class="text-muted-foreground text-center text-sm">
                    {{ $t('auth.haveAccount') }}
                    <a href="#" class="text-foreground font-medium underline underline-offset-4" @click.prevent="toggleMode">
                      {{ $t('auth.backToLogin') }}
                    </a>
                  </p>
                </FieldGroup>
              </form>
            </CardContent>
          </Card>

          <ul class="login-features text-muted-foreground flex flex-col gap-2 text-sm">
            <li v-for="key in (isRegisterMode ? registerFeatures : loginFeatures)" :key="key" class="flex items-center gap-2">
              <CheckIcon class="text-primary size-4 shrink-0" />{{ $t(key) }}
            </li>
          </ul>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import BrandLogo from '@/components/gs/BrandLogo.vue'
import { ref, reactive, nextTick, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { ArrowRightIcon, CheckIcon, ChevronDownIcon, EyeIcon, EyeOffIcon, GlobeIcon, LinkIcon, Loader2Icon } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Field, FieldError, FieldGroup, FieldLabel, FieldSeparator } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Carousel, CarouselContent, CarouselItem, type CarouselApi } from '@/components/ui/carousel'
import { DropdownMenu, DropdownMenuContent, DropdownMenuRadioGroup, DropdownMenuRadioItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { validateForm, type FieldRule } from '@/lib/formRules'
import { useRoleLabel } from '@/composables/useRoleLabel'
import { notifyLoginSuccess } from '@/utils/loginNotify'
import { canRegister } from './registrationPolicy'
import { newPasswordRules } from '@/utils/passwordPolicy'
import {
  login,
  register,
  getOIDCAuthorizationURL,
  getOIDCConfig,
  autoSetup,
  getAuthConfig,
  userInfoFromApi,
  getInvitationByToken,
  registerByInvite,
  type InviteLookup,
} from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { publicSiteUrl } from '@/utils/runtimeConfig'

// Import screenshot images
import screenshot1 from '@/assets/img/screenshot-1.svg'
import screenshot2 from '@/assets/img/screenshot-2.svg'
import screenshot3 from '@/assets/img/screenshot-3.svg'
import screenshot4 from '@/assets/img/screenshot-4.svg'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const landingSiteUrl = publicSiteUrl()
const { t, tm, locale } = useI18n()
const { formatRole, roleIcon } = useRoleLabel()

// Carousel slides data
const slides = [
  {
    image: screenshot4,
    title: t('platform.carousel.agenticRagTitle'),
    description: t('platform.carousel.agenticRagDesc')
  },
  {
    image: screenshot2,
    title: t('platform.carousel.hybridSearchTitle'),
    description: t('platform.carousel.hybridSearchDesc')
  },
  {
    image: screenshot3,
    title: t('platform.carousel.wikiTitle'),
    description: t('platform.carousel.wikiDesc')
  },
  {
    image: screenshot1,
    title: t('platform.carousel.smartDocRetrievalTitle'),
    description: t('platform.carousel.smartDocRetrievalDesc')
  }
]

// Erreurs affichées sous chaque champ
const loginErrors = ref<Record<string, string>>({})
const registerErrors = ref<Record<string, string>>({})
const showPassword = ref(false)

// Carrousel des captures : défilement automatique toutes les 4 s, pastilles cliquables
const carouselApi = ref<CarouselApi>()
const activeSlide = ref(0)
let carouselTimer: ReturnType<typeof setInterval> | undefined
const onCarouselInit = (api: CarouselApi) => {
  carouselApi.value = api
  api?.on('select', () => { activeSlide.value = api.selectedScrollSnap() })
  if (!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
    carouselTimer = setInterval(() => api?.scrollNext(), 4000)
  }
}
onBeforeUnmount(() => { if (carouselTimer) clearInterval(carouselTimer) })

// State management
const loading = ref(false)
const oidcLoading = ref(false)
const isRegisterMode = ref(false)
const oidcEnabled = ref(false)
const oidcProviderName = ref('')
// Wait for configuration before showing a registration entry.
const registrationMode = ref('')
const registrationEnabled = computed(() => canRegister(registrationMode.value, !!inviteLookup.value))
const complexPasswordEnabled = ref(false)

// invite-link state. When the URL carries ?token=xxx we resolve it to
// the originating tenant + role and switch the form into a "register
// via invitation" mode when invitation registration is enabled. Submitting the register
// form with this set hits /auth/register-by-invite (auto-login on
// success) instead of /auth/register.
const inviteToken = ref('')
const inviteLookup = ref<InviteLookup | null>(null)
const inviteLookupError = ref('')
const inviteLookupLoading = ref(false)

// Language options
const languageOptions = [
  { value: 'fr-FR', label: 'Français', shortLabel: 'FR', flag: '🇫🇷' },
  { value: 'en-US', label: 'English', shortLabel: 'EN', flag: '🇺🇸' }
]

const currentLanguage = computed(() => locale.value)
const oidcLoginText = computed(() => {
  if (oidcProviderName.value) {
    return t('auth.oidcLoginWithProvider', { provider: oidcProviderName.value })
  }
  return t('auth.oidcLogin')
})
const loginFeatures = ['platform.multimodalParsing', 'platform.hybridSearchEngine', 'platform.ragQandA']
const registerFeatures = ['platform.independentTenant', 'platform.fullApiAccess', 'platform.knowledgeBaseManagement']
const registerFields = [
  { name: 'username', label: 'auth.username', placeholder: 'auth.usernamePlaceholder', type: 'text', autocomplete: 'username' },
  { name: 'email', label: 'auth.email', placeholder: 'auth.emailPlaceholder', type: 'email', autocomplete: 'email' },
  { name: 'password', label: 'auth.password', placeholder: 'auth.passwordPlaceholder', type: 'password', autocomplete: 'new-password' },
  { name: 'confirmPassword', label: 'auth.confirmPassword', placeholder: 'auth.confirmPasswordPlaceholder', type: 'password', autocomplete: 'new-password' },
]
const currentLangOption = computed(() => languageOptions.find(l => l.value === currentLanguage.value))

// Login form data
const formData = reactive<{ [key: string]: any }>({
  email: '',
  password: '',
})

// Dev-only shortcut. Values come from the git-ignored frontend/.env.development.local,
// and the DEV guard removes this from production builds.
const devLogin = import.meta.env.DEV && import.meta.env.VITE_DEV_LOGIN_EMAIL
  ? {
      email: import.meta.env.VITE_DEV_LOGIN_EMAIL as string,
      password: import.meta.env.VITE_DEV_LOGIN_PASSWORD as string,
    }
  : null

const fillDevLogin = () => {
  if (devLogin) Object.assign(formData, devLogin)
}

// Register form data
const registerData = reactive<{ [key: string]: any }>({
  username: '',
  email: '',
  password: '',
  confirmPassword: ''
})

// Login form validation rules
const formRules = computed<Record<string, FieldRule[]>>(() => ({
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
    { min: 8, message: t('auth.passwordMinLength'), type: 'error' },
    { max: 32, message: t('auth.passwordMaxLength'), type: 'error' }
  ],
}))

// Register form validation rules
const registerRules = computed<Record<string, FieldRule[]>>(() => ({
  username: [
    { required: true, message: t('auth.usernameRequired'), type: 'error' },
    { min: 2, message: t('auth.usernameMinLength'), type: 'error' },
    { max: 20, message: t('auth.usernameMaxLength'), type: 'error' },
    {
      pattern: /^[a-zA-Z0-9_\u4e00-\u9fa5]+$/,
      message: t('auth.usernameInvalid'),
      type: 'error'
    }
  ],
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: newPasswordRules(t, complexPasswordEnabled.value),
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), type: 'error' },
    {
      validator: (val: string) => val === registerData.password,
      message: t('auth.passwordMismatch'),
      type: 'error'
    }
  ]
}))

// Toggle login/register mode
const toggleMode = () => {
  isRegisterMode.value = !isRegisterMode.value && registrationEnabled.value
  loginErrors.value = {}
  registerErrors.value = {}

  Object.keys(registerData).forEach(key => {
    (registerData as any)[key] = ''
  })
}

// Select language
const selectLanguage = (lang: string) => {
  locale.value = lang
  localStorage.setItem('locale', lang)
  toast.success(t('language.languageSaved'))
}

const persistLoginResponse = async (response: any, skipRedirect = false) => {
  // Backend renamed `tenant` to `active_tenant` and added `memberships`
  // when tenant-level RBAC landed (issue #1303). The two are otherwise
  // identical — `active_tenant` is the tenant whose ID is encoded in the
  // JWT, defaulting to the user's home tenant on a fresh login.
  const activeTenant = response.active_tenant || response.tenant
  if (response.user && response.token) {
    // user.tenant_id must be the user's HOME tenant (the immutable row
    // on the users table); useHomeTenant() and the home-badge logic both
    // assume so. The ACTIVE tenant (which can differ from home when the
    // server honoured a remembered last-active-tenant preference) is
    // expressed separately via setSelectedTenant below.
    const homeTenantIdRaw = response.user.tenant_id ?? activeTenant?.id ?? ''
    authStore.setUser(userInfoFromApi(response.user, homeTenantIdRaw))
    authStore.setToken(response.token)
    if (response.refresh_token) {
      authStore.setRefreshToken(response.refresh_token)
    }
    if (activeTenant) {
      authStore.setTenant({
        id: String(activeTenant.id) || '',
        name: activeTenant.name || '',
        owner_id: response.user.id || '',
        created_at: activeTenant.created_at || new Date().toISOString(),
        updated_at: activeTenant.updated_at || new Date().toISOString()
      })
    } else {
      authStore.setTenant(null)
    }
    if (Array.isArray(response.memberships)) {
      authStore.setMemberships(response.memberships)
    }
    // If the backend dropped us into a non-home tenant (honoured a
    // remembered "last active tenant" preference), set the override so
    // subsequent requests carry X-Tenant-ID and the UI stays consistent.
    // Otherwise clear any stale override left in localStorage by a
    // previous session for a different account.
    const activeIdNum = Number(activeTenant?.id)
    const homeIdNum = Number(homeTenantIdRaw)
    if (Number.isFinite(activeIdNum) && Number.isFinite(homeIdNum) && activeIdNum !== homeIdNum) {
      authStore.setSelectedTenant(activeIdNum, activeTenant?.name || null)
    } else {
      authStore.setSelectedTenant(null, null)
    }
  }

  // Pull runtime capabilities (including whether ordinary users may create
  // workspaces) before entering the main UI so create actions never flash
  // briefly when the deployment is invitation-only.
  await authStore.refreshFromAuthMe()
  await nextTick()
  if (skipRedirect) return
  router.replace(authStore.hasValidTenant ? '/platform/knowledge-bases' : '/onboarding/workspace')
}

const getBackendOIDCRedirectURI = () => `${window.location.origin}/api/v1/auth/oidc/callback`

const loadOIDCConfig = async () => {
  try {
    const response = await getOIDCConfig()
    oidcEnabled.value = !!response.success && !!response.enabled
    oidcProviderName.value = response.provider_display_name || ''
  } catch {
    oidcEnabled.value = false
    oidcProviderName.value = ''
  }
}

// Registration stays hidden if configuration cannot be loaded.
const loadAuthConfig = async () => {
  try {
    const response = await getAuthConfig()
    registrationMode.value = response.success ? response.registration_mode : ''
    complexPasswordEnabled.value = response.complex_password_enabled
  } catch {
    registrationMode.value = ''
    complexPasswordEnabled.value = false
  }
}

const handleOIDCLogin = async () => {
  try {
    oidcLoading.value = true
    const response = await getOIDCAuthorizationURL(getBackendOIDCRedirectURI())
    const authorizationURL = response.authorization_url

    if (!response.success || !authorizationURL) {
      toast.error(response.message || t('auth.oidcLoginFailed'))
      return
    }

    // 跳转 IdP 会丢失 URL 中的 token，暂存到 sessionStorage，回调后由 App.vue 兑换。
    if (inviteToken.value) {
      sessionStorage.setItem('weknora_pending_invite_token', inviteToken.value)
    }
    window.location.href = authorizationURL
  } catch (error: any) {
    console.error('OIDC 登录跳转失败:', error)
    toast.error(error.message || t('auth.oidcLoginFailed'))
  } finally {
    oidcLoading.value = false
  }
}

// 用 token 加入空间并进入应用。会话此时已有效，故即便 token 失效也照常进入（避免困在登录页）。
const acceptAndEnter = async (token: string) => {
  loading.value = true
  try {
    const result = await authStore.acceptInvitationByTokenAndRefresh(token)
    if (result.ok) {
      toast.success(t('inviteRegister.joined'))
    } else {
      toast.warning(t('inviteRegister.invalidBody'))
    }
  } catch {
    toast.warning(t('inviteRegister.invalidBody'))
  } finally {
    loading.value = false
    await nextTick()
    router.replace('/platform/knowledge-bases')
  }
}

// Handle login
const handleLogin = async () => {
  try {
    loginErrors.value = await validateForm(formData, formRules.value)
    if (Object.keys(loginErrors.value).length) return

    loading.value = true

    const response = await login({
      email: formData.email,
      password: formData.password,
    })

    if (response.success) {
      if (inviteToken.value) {
        // 从邀请链接登录：持久化会话后兑换 token 并进入对应空间。
        await persistLoginResponse(response, true)
        await acceptAndEnter(inviteToken.value)
        return
      }
      await persistLoginResponse(response)
      notifyLoginSuccess(response, t, tm, formatRole, roleIcon)
    } else {
      toast.error(response.message || t('auth.loginError'))
    }
  } catch (error: any) {
    console.error('登录错误:', error)
    toast.error(error.message || t('auth.loginErrorRetry'))
  } finally {
    loading.value = false
  }
}

// Handle registration. Dispatches based on whether the user arrived
// with a share-link token: with token -> register-by-invite (auto-
// login on success); without -> the normal self-service register
// (drops back to the login form for the user to sign in).
const handleRegister = async () => {
  if (!registrationEnabled.value) return
  try {
    registerErrors.value = await validateForm(registerData, registerRules.value)
    if (Object.keys(registerErrors.value).length) return

    loading.value = true

    if (inviteToken.value) {
      const response = await registerByInvite({
        token: inviteToken.value,
        username: registerData.username,
        email: registerData.email,
        password: registerData.password,
      })
      if (!response.success) {
        toast.error(response.message || t('auth.registerFailed'))
        return
      }
      toast.success(t('auth.registerSuccess'))
      // register-by-invite returns the same shape as login (token +
      // active_tenant + memberships), so reuse the login persistence
      // path — same store writes, same redirect target.
      await persistLoginResponse(response)
      return
    }

    const response = await register({
      username: registerData.username,
      email: registerData.email,
      password: registerData.password
    })

    if (response.success) {
      toast.success(t('auth.registerSuccess'))

      // Switch to login mode and fill in email
      isRegisterMode.value = false
      formData.email = registerData.email

      // Clear register form
      Object.keys(registerData).forEach(key => {
        (registerData as any)[key] = ''
      })
    } else {
      toast.error(response.message || t('auth.registerFailed'))
    }
  } catch (error: any) {
    console.error('注册错误:', error)
    toast.error(error.message || t('auth.registerError'))
  } finally {
    loading.value = false
  }
}

// Check if already logged in; for lite edition, attempt transparent auto-setup
onMounted(async () => {
  // Share-link landing: ?token=xxx switches the form into invite-
  // register mode before any other auto-flow (logged-in redirect /
  // auto-setup / OIDC) gets a chance to redirect. Resolution failure
  // surfaces inline; the user can still log in normally if they
  // already have an account. We check this BEFORE the isLoggedIn
  // redirect so an existing session doesn't bounce the user to
  // /platform (and possibly back to /login if the session is stale),
  // dropping the invite token along the way.
  const tokenFromQuery = String(route.query.token || '').trim()
  if (tokenFromQuery) {
    inviteToken.value = tokenFromQuery
    inviteLookupLoading.value = true
    // 1. 先校验 token：无效/过期则停在登录页报错，不进注册模式。
    try {
      const resp = await getInvitationByToken(tokenFromQuery)
      if (resp.success && resp.data) {
        inviteLookup.value = resp.data
      } else {
        inviteLookupError.value = resp.message || t('inviteRegister.invalidBody')
        loadOIDCConfig()
        loadAuthConfig()
        return
      }
    } catch {
      inviteLookupError.value = t('inviteRegister.invalidBody')
      loadOIDCConfig()
      loadAuthConfig()
      return
    } finally {
      inviteLookupLoading.value = false
    }

    // 2. 已登录则直接兑换 token 进入空间（三种模式通用）。
    if (authStore.isLoggedIn && (await authStore.refreshFromAuthMe())) {
      await acceptAndEnter(tokenFromQuery)
      return
    }

    // 3. Only enabled registration modes may create an invited account.
    await loadAuthConfig()
    isRegisterMode.value = registrationEnabled.value
    loadOIDCConfig()
    return
  }

  if (authStore.isLoggedIn) {
    router.replace('/platform/knowledge-bases')
    return
  }

  localStorage.removeItem('weknora_auto_setup_failed')
  try {
    const response = await autoSetup()
    if (response.success) {
      authStore.setLiteMode(true)
      await persistLoginResponse(response)
      return
    }
  } catch {
    // Auto-setup may be unavailable outside the native Lite shell.
  }

  loadOIDCConfig()
  loadAuthConfig()
})
</script>

<style scoped>
/* Vitrine : dégradé tiré de la couleur principale du thème (--td-brand-color),
   identique en clair et en sombre. Il suit le thème choisi (terre cuite pour « claude »). */
.login-showcase {
  background:
    radial-gradient(circle at 15% 20%, rgb(255 255 255 / 0.12), transparent 45%),
    linear-gradient(160deg, color-mix(in srgb, var(--td-brand-color) 30%, black) 0%,
      color-mix(in srgb, var(--td-brand-color) 70%, black) 45%, var(--td-brand-color) 75%,
      color-mix(in srgb, var(--td-brand-color) 80%, white) 100%);
}
</style>
