<template>
  <!-- Choix de l'espace de travail après la première connexion (shadcn-vue). -->
  <main class="workspace-onboarding gs-ui bg-muted/40 grid place-items-center px-4 py-8">
    <Card class="workspace-card w-full max-w-lg text-center">
      <CardHeader class="items-center gap-3">
        <div class="bg-primary/10 ring-primary/20 mx-auto grid size-18 place-items-center rounded-2xl ring-1" aria-hidden="true">
          <BrandLogo class="w-13" alt="" />
        </div>
        <CardTitle class="text-2xl text-balance">
          {{ authStore.canCreateTenant ? $t('auth.workspaceOnboarding.title') : $t('auth.workspaceOnboarding.inviteOnlyTitle') }}
        </CardTitle>
        <CardDescription class="text-base leading-relaxed">
          {{ authStore.canCreateTenant ? $t('auth.workspaceOnboarding.description') : $t('auth.workspaceOnboarding.inviteOnlyDescription') }}
        </CardDescription>
      </CardHeader>

      <CardContent class="flex flex-col gap-4">
        <div v-if="policyLoading" class="text-muted-foreground flex min-h-12 items-center justify-center gap-2 text-sm">
          <Loader2Icon class="size-4 animate-spin" />
          <span>{{ $t('auth.workspaceOnboarding.loadingPolicy') }}</span>
        </div>
        <Alert v-else-if="policyLoadFailed" variant="destructive" role="alert" class="text-left">
          <CircleAlertIcon />
          <AlertDescription class="flex flex-wrap items-center gap-2">
            {{ $t('auth.workspaceOnboarding.policyLoadFailed') }}
            <Button size="sm" variant="link" class="h-auto p-0" @click="loadPolicy">{{ $t('auth.workspaceOnboarding.retry') }}</Button>
          </AlertDescription>
        </Alert>

        <template v-else>
          <Alert v-if="!authStore.canCreateTenant" class="text-left">
            <LockIcon />
            <AlertDescription>{{ $t('auth.workspaceOnboarding.inviteOnlyNotice') }}</AlertDescription>
          </Alert>
          <div class="grid gap-3" :class="authStore.canCreateTenant ? 'sm:grid-cols-2' : ''">
            <Button v-if="authStore.canCreateTenant" size="lg" @click="createVisible = true">
              <PlusIcon />{{ $t('auth.workspaceOnboarding.create') }}
            </Button>
            <Button size="lg" :variant="authStore.canCreateTenant ? 'outline' : 'default'" @click="invitationsVisible = true">
              <MailIcon />{{ $t('auth.workspaceOnboarding.invitations') }}
              <Badge v-if="authStore.pendingInvitationCount > 0" variant="info">{{ authStore.pendingInvitationCount }}</Badge>
            </Button>
          </div>
        </template>

        <p v-if="!policyLoading && !policyLoadFailed" class="text-muted-foreground text-sm leading-relaxed">
          {{ authStore.canCreateTenant ? $t('auth.workspaceOnboarding.help') : $t('auth.workspaceOnboarding.inviteOnlyHelp') }}
        </p>
      </CardContent>
      <CardFooter class="justify-center">
        <Button variant="ghost" class="text-muted-foreground min-h-11" @click="handleLogout">{{ $t('auth.logout') }}</Button>
      </CardFooter>
    </Card>

    <CreateTenantDialog v-model:visible="createVisible" @created="onTenantCreated" />
    <MyInvitationsDialog v-model:visible="invitationsVisible" />
  </main>
</template>

<script setup lang="ts">
import BrandLogo from '@/components/gs/BrandLogo.vue'
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { CircleAlertIcon, Loader2Icon, LockIcon, MailIcon, PlusIcon } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'
import CreateTenantDialog from '@/components/CreateTenantDialog.vue'
import MyInvitationsDialog from '@/components/MyInvitationsDialog.vue'
import { logout as logoutApi } from '@/api/auth'
import type { TenantInfo } from '@/api/tenant'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const createVisible = ref(false)
const invitationsVisible = ref(false)
const policyLoading = ref(true)
const policyLoadFailed = ref(false)

async function loadPolicy() {
  policyLoading.value = true
  policyLoadFailed.value = false
  try {
    const refreshed = await authStore.refreshFromAuthMe()
    if (!refreshed) {
      policyLoadFailed.value = true
      return
    }
    await authStore.fetchPendingInvitationCount()
  } finally {
    policyLoading.value = false
  }
}

onMounted(async () => {
  await loadPolicy()
})

watch(
  () => authStore.hasValidTenant,
  (ready) => {
    if (ready) router.replace('/platform/knowledge-bases')
  },
)

async function onTenantCreated(tenant: TenantInfo) {
  await authStore.refreshFromAuthMe()
  authStore.setSelectedTenant(tenant.id, tenant.name)
  await router.replace('/platform/knowledge-bases')
}

async function handleLogout() {
  await logoutApi()
  authStore.logout()
  await router.replace('/login')
}
</script>

<style scoped>
.workspace-onboarding {
  min-height: 100vh;
  min-height: calc(100dvh / var(--app-zoom, 1));
  padding-top: max(32px, env(safe-area-inset-top));
  padding-bottom: max(32px, env(safe-area-inset-bottom));
}
</style>
