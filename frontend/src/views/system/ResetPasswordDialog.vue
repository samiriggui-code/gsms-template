<!--
  ResetPasswordDialog: SystemAdmin "reset user password" in-place popup
  for a user row.

  The trigger button goes in the default slot. The parent owns visibility
  via v-model:visible and relays the `announced` event into its sr-only
  live region.
-->
<template>
  <Popover :open="visible && active" @update:open="onVisibleChange">
<PopoverTrigger as-child><span class="system-admin-action-popup-anchor">
      <slot />
    </span></PopoverTrigger>
<PopoverContent side="left" align="start" class="gs-ui w-auto p-1 wk-popover wk-popover--form system-admin-action-popup-overlay">
      <div class="system-admin-action-popup-inner" @click.stop>
        <div class="system-admin-action-popup-title">
          {{ t('system.globalSettings.passwordReset.dialogTitle') }}
        </div>
        <p class="system-admin-action-popup-hint">
          {{ t('system.globalSettings.passwordReset.warning') }}
        </p>
        <form class="system-admin-action-popup-form flex flex-col gap-3" novalidate @submit.prevent="submit">
          <Field :data-invalid="!!formErrors.email || undefined">
            <FieldLabel>{{ t('system.globalSettings.passwordReset.emailLabel') }}</FieldLabel>
            <div class="system-admin-action-popup-target">{{ email }}</div>
            <FieldError v-if="formErrors.email">{{ formErrors.email }}</FieldError>
          </Field>
          <Field :data-invalid="!!formErrors.newPassword || undefined">
            <FieldLabel :for="`reset-newPassword`">{{ t('system.globalSettings.passwordReset.newPasswordLabel') }}</FieldLabel>
            <InputGroup>
              <InputGroupAddon><AppIcon name="lock-on" /></InputGroupAddon>
              <InputGroupInput :id="`reset-newPassword`" v-model="form.newPassword" type="password" autocomplete="new-password"
                :disabled="submitting" :aria-invalid="!!formErrors.newPassword || undefined"
                :placeholder="t('system.globalSettings.passwordReset.newPasswordPlaceholder')" />
            </InputGroup>
            <FieldError v-if="formErrors.newPassword">{{ formErrors.newPassword }}</FieldError>
          </Field>
          <Field :data-invalid="!!formErrors.confirmPassword || undefined">
            <FieldLabel :for="`reset-confirmPassword`">{{ t('system.globalSettings.passwordReset.confirmPasswordLabel') }}</FieldLabel>
            <InputGroup>
              <InputGroupAddon><AppIcon name="lock-on" /></InputGroupAddon>
              <InputGroupInput :id="`reset-confirmPassword`" v-model="form.confirmPassword" type="password" autocomplete="new-password"
                :disabled="submitting" :aria-invalid="!!formErrors.confirmPassword || undefined"
                :placeholder="t('system.globalSettings.passwordReset.confirmPasswordPlaceholder')" @keydown.enter="submit" />
            </InputGroup>
            <FieldError v-if="formErrors.confirmPassword">{{ formErrors.confirmPassword }}</FieldError>
          </Field>
        </form>
        <div class="system-admin-action-popup-footer">
          <Button variant="outline" :disabled="submitting" @click="emit('update:visible', false)">
            {{ t('system.globalSettings.confirm.cancelBtn') }}
          </Button>
          <Button variant="destructive" :disabled="submitting" @click="submit"><Spinner v-if="submitting" />
            {{ t('system.globalSettings.passwordReset.confirmBtn') }}
          </Button>
        </div>
      </div>
    </PopoverContent>
</Popover>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { validateForm, type FieldRule } from '@/lib/formRules'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { useI18n } from 'vue-i18n'
import { resetUserPassword } from '@/api/system'
import { getAuthConfig } from '@/api/auth'
import { newPasswordRules } from '@/utils/passwordPolicy'

// Hide the teleported popup on other tabs without discarding a pending reset.
const props = defineProps<{ visible: boolean; active: boolean; email: string }>()
const emit = defineEmits<{
  'update:visible': [boolean]
  announced: [string]
  'busy-change': [boolean]
}>()

const { t } = useI18n()

const submitting = ref(false)
watch(submitting, value => emit('busy-change', value), { flush: 'sync' })
// Erreurs par champ (mêmes règles qu'avant, appliquées par lib/formRules).
const formErrors = ref<Record<string, string>>({})
const form = reactive({
  email: '',
  newPassword: '',
  confirmPassword: '',
})
const complexPasswordEnabled = ref(false)

const loadAuthConfig = async () => {
  try {
    const resp = await getAuthConfig()
    complexPasswordEnabled.value = !!resp.complex_password_enabled
  } catch (err: any) {
    const msg = err?.message || t('system.globalSettings.messages.loadFailed')
    toast.error(msg)
    complexPasswordEnabled.value = false
  }
}

const rules = computed<Record<string, FieldRule[]>>(() => ({
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  newPassword: newPasswordRules(t, complexPasswordEnabled.value),
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), trigger: 'blur' },
    {
      validator: (value: string) => value === form.newPassword,
      message: t('auth.passwordMismatch'),
      trigger: 'blur',
    },
  ],
}))

function resetFormFields() {
  form.email = props.email
  form.newPassword = ''
  form.confirmPassword = ''
  formErrors.value = {}
}

// destroy-on-close remounts the form DOM on every open, so the fields
// clear passwords and stale inline errors while preserving the selected user.
watch(() => props.visible, async (visible) => {
  if (!visible) {
    resetFormFields()
    return
  }
  resetFormFields()
  await loadAuthConfig()
  await nextTick()
  formErrors.value = {}
})

function onVisibleChange(visible: boolean) {
  // Never let an outside click or Esc collapse the popup while a reset
  // roundtrip is in flight, so the write can't be orphaned. Emitting
  // nothing keeps the parent's v-model:visible true and the popup open.
  if (!visible && submitting.value) return
  emit('update:visible', visible)
}

async function submit() {
  if (submitting.value) return
  submitting.value = true
  try {
    formErrors.value = await validateForm(form, rules.value)
    if (Object.keys(formErrors.value).length) return
    await resetUserPassword({
      email: form.email.trim(),
      new_password: form.newPassword,
    })
    const success = t('system.globalSettings.passwordReset.success')
    emit('announced', success)
    toast.success(success)
    emit('update:visible', false)
  } catch (err: any) {
    const msg = err?.message || t('system.globalSettings.passwordReset.failed')
    emit('announced', msg)
    toast.error(msg)
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="less">
@import './systemAdminDialog.less';
</style>
