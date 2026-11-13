<!--
  CreateUserDialog: SystemAdmin "Create user" in-place popup.

  Anchors to the page action via the default slot, matching TenantMembers
  invite and UserProfile password popups. Form (username + email +
  auto-generate toggle) and, when the server mints a one-time password, a
  reveal view that must be acknowledged before the popup can close. Esc is
  captured on window so the parent Settings modal cannot unmount this and
  discard the password. The idempotent retry path closes with its own
  success toast instead.

  Visibility is owned by the parent via v-model:visible. Every user-visible
  message is also emitted via `announced` so the parent's sr-only live
  region can relay it. Shared popup chrome comes from systemAdminDialog.less.
-->
<template>
  <Popover :open="visible && active" @update:open="onVisibleChange">
    <PopoverTrigger as-child>
      <span class="system-admin-action-popup-anchor">
        <slot />
      </span>
    </PopoverTrigger>
    <PopoverContent side="left" align="start"
      class="gs-ui w-auto p-1 wk-popover wk-popover--form system-admin-action-popup-overlay">
      <div class="system-admin-action-popup-inner" @click.stop>
        <div class="system-admin-action-popup-title">
          {{ createUserSuccess
            ? t('system.globalSettings.createUser.generated.successTitle')
            : t('system.globalSettings.createUser.dialogTitle') }}
        </div>
        <p class="system-admin-action-popup-hint">
          {{ createUserSuccess
            ? t('system.globalSettings.createUser.generated.successBody')
            : t('system.globalSettings.createUser.warning') }}
        </p>
        <template v-if="createUserSuccess">
          <div class="create-user-reveal">
            <div class="create-user-reveal-item">
              <span class="create-user-reveal-label">
                {{ t('system.globalSettings.createUser.generated.usernameLabel') }}
              </span>
              <span class="create-user-reveal-value">{{ createUserSuccess.username }}</span>
            </div>
            <div class="create-user-reveal-item">
              <span class="create-user-reveal-label">
                {{ t('system.globalSettings.createUser.generated.emailLabel') }}
              </span>
              <span class="create-user-reveal-value">{{ createUserSuccess.email }}</span>
            </div>
            <div class="create-user-reveal-item">
              <span class="create-user-reveal-label">
                {{ t('system.globalSettings.createUser.generated.passwordLabel') }}
              </span>
              <pre
                class="create-user-reveal-value create-user-reveal-value--mono">{{ createUserSuccess.generatedPassword }}</pre>
            </div>
          </div>
          <div class="system-admin-action-popup-footer">
            <Button variant="outline" @click="copyAccountDetails" class="border-primary text-primary hover:text-primary">
              {{ t('system.globalSettings.createUser.generated.copyBtn') }}
            </Button>
            <Button @click="acknowledge">
              {{ t('system.globalSettings.createUser.generated.acknowledgeBtn') }}
            </Button>
          </div>
        </template>
        <template v-else>
          <form class="system-admin-action-popup-form flex flex-col gap-3" novalidate @submit.prevent="submit">
            <Field :data-invalid="!!formErrors.username || undefined">
              <FieldLabel for="create-username">{{ t('system.globalSettings.createUser.usernameLabel') }}</FieldLabel>
              <Input id="create-username" v-model="form.username" type="text" autocomplete="off" :disabled="submitting"
                :aria-invalid="!!formErrors.username || undefined" :placeholder="t('system.globalSettings.createUser.usernamePlaceholder')" />
              <FieldError v-if="formErrors.username">{{ formErrors.username }}</FieldError>
            </Field>
            <Field :data-invalid="!!formErrors.email || undefined">
              <FieldLabel for="create-email">{{ t('system.globalSettings.createUser.emailLabel') }}</FieldLabel>
              <Input id="create-email" v-model="form.email" type="text" autocomplete="off" :disabled="submitting"
                :aria-invalid="!!formErrors.email || undefined" :placeholder="t('system.globalSettings.createUser.emailPlaceholder')" />
              <FieldError v-if="formErrors.email">{{ formErrors.email }}</FieldError>
            </Field>
            <Label class="flex items-center gap-2 font-normal"><Checkbox v-model="form.autoGenerate" :disabled="submitting" />{{ t('system.globalSettings.createUser.autoGenerateLabel') }}</Label>
            <template v-if="!form.autoGenerate">
              <Field :data-invalid="!!formErrors.newPassword || undefined">
                <FieldLabel for="create-newPassword">{{ t('system.globalSettings.createUser.newPasswordLabel') }}</FieldLabel>
                <InputGroup>
                  <InputGroupAddon><AppIcon name="lock-on" /></InputGroupAddon>
                  <InputGroupInput id="create-newPassword" v-model="form.newPassword" type="password" autocomplete="new-password"
                    :disabled="submitting" :aria-invalid="!!formErrors.newPassword || undefined"
                    :placeholder="t('system.globalSettings.createUser.newPasswordPlaceholder')" />
                </InputGroup>
                <FieldError v-if="formErrors.newPassword">{{ formErrors.newPassword }}</FieldError>
              </Field>
              <Field :data-invalid="!!formErrors.confirmPassword || undefined">
                <FieldLabel for="create-confirmPassword">{{ t('system.globalSettings.createUser.confirmPasswordLabel') }}</FieldLabel>
                <InputGroup>
                  <InputGroupAddon><AppIcon name="lock-on" /></InputGroupAddon>
                  <InputGroupInput id="create-confirmPassword" v-model="form.confirmPassword" type="password" autocomplete="new-password"
                    :disabled="submitting" :aria-invalid="!!formErrors.confirmPassword || undefined"
                    :placeholder="t('system.globalSettings.createUser.confirmPasswordPlaceholder')"
                    @keydown.enter="submit" />
                </InputGroup>
                <FieldError v-if="formErrors.confirmPassword">{{ formErrors.confirmPassword }}</FieldError>
              </Field>
            </template>
          </form>
          <div class="system-admin-action-popup-footer">
            <Button variant="outline" :disabled="submitting" @click="emit('update:visible', false)">
              {{ t('system.globalSettings.confirm.cancelBtn') }}
            </Button>
            <Button :disabled="submitting" @click="submit"><Spinner v-if="submitting" />
              {{ t('system.globalSettings.createUser.confirmBtn') }}
            </Button>
          </div>
        </template>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { validateForm, type FieldRule } from '@/lib/formRules'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { useI18n } from 'vue-i18n'
import { createSystemUser, type CreateSystemUserRequest } from '@/api/system'
import { getAuthConfig } from '@/api/auth'
import { copyWithToast } from '@/utils/clipboard'
import { newPasswordRules } from '@/utils/passwordPolicy'
import {
  applyCreateUserResponse,
  captureLockedEscape,
  formatCreateUserCredentials,
  resolveCreateUserView,
  shouldAcceptCreateUserSubmit,
  type CreateUserReveal,
} from './createUserDialogState'

const props = defineProps<{ visible: boolean; active: boolean }>()
const emit = defineEmits<{
  'update:visible': [boolean]
  announced: [string]
  created: []
}>()

const { t } = useI18n()

const submitting = ref(false)
const dismissing = ref(false)
const formErrors = ref<Record<string, string>>({})
const form = reactive({
  username: '',
  email: '',
  autoGenerate: true,
  newPassword: '',
  confirmPassword: '',
})
const createUserSuccess = ref<CreateUserReveal | null>(null)
const locked = computed(() => submitting.value || createUserSuccess.value !== null)
const complexPasswordEnabled = ref(false)

const loadAuthConfig = async () => {
  const resp = await getAuthConfig()
  complexPasswordEnabled.value = !!resp.complex_password_enabled
  if (!resp.success) {
    toast.warning(t('system.globalSettings.messages.loadFailed'))
  }
}

const rules = computed<Record<string, FieldRule[]>>(() => ({
  username: [
    { required: true, message: t('system.globalSettings.createUser.validation.usernameRequired'), trigger: 'blur' },
    { min: 2, max: 50, message: t('system.globalSettings.createUser.validation.usernameLength'), trigger: 'blur' },
  ],
  email: [
    { required: true, message: t('system.globalSettings.createUser.validation.emailRequired'), trigger: 'blur' },
    { email: true, message: t('system.globalSettings.createUser.validation.emailInvalid'), trigger: 'blur' },
  ],
  newPassword: newPasswordRules(t, complexPasswordEnabled.value),
  confirmPassword: [
    { required: true, message: t('system.globalSettings.createUser.validation.confirmRequired'), trigger: 'blur' },
    {
      validator: (value: string) => value === form.newPassword,
      message: t('system.globalSettings.createUser.validation.passwordMismatch'),
      trigger: 'blur',
    },
  ],
}))

watch(() => props.visible, async (visible) => {
  if (!visible) {
    createUserSuccess.value = null
    dismissing.value = false
    resetFormFields()
    return
  }
  dismissing.value = false
  createUserSuccess.value = null
  resetFormFields()
  await loadAuthConfig()
  await nextTick()
  formErrors.value = {}
})

function onVisibleChange(visible: boolean) {
  if (!visible && locked.value && !dismissing.value) return
  emit('update:visible', visible)
}

function onWindowEscCapture(e: KeyboardEvent) {
  captureLockedEscape(props.visible, locked.value && !dismissing.value, e)
}

onMounted(() => {
  window.addEventListener('keydown', onWindowEscCapture, true)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onWindowEscCapture, true)
})

function resetFormFields() {
  form.username = ''
  form.email = ''
  form.autoGenerate = true
  form.newPassword = ''
  form.confirmPassword = ''
  formErrors.value = {}
}

function announce(msg: string, kind: 'success' | 'error' = 'success') {
  emit('announced', msg)
  if (kind === 'error') {
    toast.error(msg)
  } else {
    toast.success(msg)
  }
}

async function submit() {
  if (!shouldAcceptCreateUserSubmit(submitting.value, createUserSuccess.value !== null)) return
  submitting.value = true
  try {
    // Comme le formulaire TDesign, on ne valide que les champs affichés.
    const shown = form.autoGenerate
      ? (({ username, email }) => ({ username, email }))(rules.value)
      : rules.value
    formErrors.value = await validateForm(form, shown)
    if (Object.keys(formErrors.value).length) return

    const payload: CreateSystemUserRequest = {
      username: form.username.trim(),
      email: form.email.trim(),
    }
    if (!form.autoGenerate) {
      payload.password = form.newPassword
    }
    const response = await createSystemUser(payload)
    emit('created')
    const view = resolveCreateUserView(
      response,
      { username: payload.username, email: payload.email },
      form.autoGenerate,
    )
    const next = applyCreateUserResponse(createUserSuccess.value, view)
    createUserSuccess.value = next.success
    if (next.notice === 'reveal') {
      emit('announced', t('system.globalSettings.createUser.success'))
    } else if (next.notice === 'created') {
      announce(t('system.globalSettings.createUser.success'))
    } else if (next.notice === 'idempotent') {
      announce(t('system.globalSettings.createUser.successIdempotent'))
    } else if (next.notice === 'missingPassword') {
      announce(t('system.globalSettings.createUser.missingPassword'), 'error')
    }
    if (next.close) {
      dismissing.value = true
      emit('update:visible', false)
    }
  } catch (err: any) {
    const msg = err?.message || t('system.globalSettings.createUser.failed')
    announce(msg, 'error')
  } finally {
    submitting.value = false
  }
}

async function copyAccountDetails() {
  if (!createUserSuccess.value) return
  await copyWithToast(
    formatCreateUserCredentials(createUserSuccess.value, {
      username: t('system.globalSettings.createUser.generated.usernameLabel'),
      email: t('system.globalSettings.createUser.generated.emailLabel'),
      password: t('system.globalSettings.createUser.generated.passwordLabel'),
    }),
    'system.globalSettings.createUser.generated.copySuccess',
  )
}

function acknowledge() {
  if (!createUserSuccess.value) return
  dismissing.value = true
  toast.success(t('system.globalSettings.createUser.success'))
  emit('update:visible', false)
}
</script>

<style lang="less">
@import './systemAdminDialog.less';

.create-user-reveal {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 2px 0 0;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-page);
  overflow: hidden;
}

.create-user-reveal-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--td-component-stroke);

  &:last-child {
    border-bottom: none;
  }
}

.create-user-reveal-label {
  font-size: var(--app-text-sm);
  line-height: 16px;
  color: var(--td-text-color-secondary);
}

.create-user-reveal-value {
  font-size: var(--app-text-base);
  line-height: 20px;
  color: var(--td-text-color-primary);
  word-break: break-all;
}

.create-user-reveal-value--mono {
  margin: 0;
  font-family: var(--td-font-family-mono);
  font-size: var(--app-text-sm);
  line-height: 18px;
  white-space: pre-wrap;
  user-select: all;
}
</style>
