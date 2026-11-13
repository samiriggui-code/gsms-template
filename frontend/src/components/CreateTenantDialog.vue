<template>
  <!-- 自助创建新工作区弹窗。任意已登录用户均可调用 POST /api/v1/tenants
       （后端 router 已去掉 g.CrossTenant() 守卫），handler 会自动把当前
       用户 EnsureOwner 成新空间的 Owner。 -->
  <Dialog :open="visible" @update:open="onVisibleUpdate">
    <DialogContent class="sm:max-w-[480px]" @interact-outside="submitting && $event.preventDefault()"
      @escape-key-down="submitting && $event.preventDefault()">
      <DialogHeader>
        <DialogTitle class="create-tenant-dialog-header">
          <AppIcon name="system-sum" :size="20" class="create-tenant-dialog-header-icon" aria-hidden="true" />
          <span class="create-tenant-dialog-header-title">{{ $t('tenant.create.dialogTitle') }}</span>
        </DialogTitle>
        <DialogDescription>{{ $t('tenant.create.dialogSubtitle') }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-4" novalidate @submit.prevent="handleSubmit">
        <Field :data-invalid="!!errors.name || undefined">
          <FieldLabel for="create-tenant-name">{{ $t('tenant.create.nameLabel') }}</FieldLabel>
          <Input id="create-tenant-name" v-model="form.name" :placeholder="$t('tenant.create.namePlaceholder')"
            :maxlength="128" autofocus :aria-invalid="!!errors.name || undefined" />
          <FieldError v-if="errors.name">{{ errors.name }}</FieldError>
        </Field>
        <Field>
          <FieldLabel for="create-tenant-description">{{ $t('tenant.create.descriptionLabel') }}</FieldLabel>
          <Textarea id="create-tenant-description" v-model="form.description"
            :placeholder="$t('tenant.create.descriptionPlaceholder')" :maxlength="512" rows="3" class="max-h-32" />
        </Field>
        <DialogFooter>
          <Button type="button" variant="outline" :disabled="submitting" @click="handleClose">
            {{ $t('tenant.create.cancel') }}
          </Button>
          <Button type="submit" :disabled="submitting">
            <Spinner v-if="submitting" />
            {{ $t('tenant.create.submit') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Spinner } from '@/components/ui/spinner'
import { validateForm, type FieldRule } from '@/lib/formRules'
import { createTenant, type TenantInfo } from '@/api/tenant'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  // 创建成功后由父组件决定如何导航（切换到新空间、刷新本地列表等）。
  (e: 'created', tenant: TenantInfo): void
}>()

const { t } = useI18n()

const errors = ref<Record<string, string>>({})
const submitting = ref(false)

const form = reactive({
  name: '',
  description: '',
})

// Trim-aware required check：t-input 的 required 不会去空白，全空格也算
// 通过；这里手动校验 trim 后非空。max 长度由 :maxlength 在键入时硬限制，
// 所以这里不再重复挂规则（避免与硬限制双重提示）。
const formRules: Record<string, FieldRule[]> = {
  name: [
    {
      validator: (val: string) => (val ?? '').trim().length > 0,
      message: t('tenant.create.nameRequired'),
    },
  ],
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      form.name = ''
      form.description = ''
      errors.value = {}
    }
  },
)

const onVisibleUpdate = (next: boolean) => {
  if (!next && submitting.value) return
  emit('update:visible', next)
}

const handleClose = () => {
  if (submitting.value) return
  emit('update:visible', false)
}

const handleSubmit = async () => {
  if (submitting.value) return
  errors.value = await validateForm(form, formRules)
  if (Object.keys(errors.value).length) return

  submitting.value = true
  try {
    const response = await createTenant({
      name: form.name.trim(),
      description: form.description.trim() || undefined,
    })
    if (!response.success || !response.data) {
      toast.error(response.message || t('tenant.create.failed'))
      return
    }
    toast.success(t('tenant.create.success'))
    emit('created', response.data)
    emit('update:visible', false)
  } catch (error: any) {
    console.error('Failed to create tenant:', error)
    toast.error(error?.message || t('tenant.create.failed'))
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="less" scoped>
.create-tenant-dialog-header {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.create-tenant-dialog-header-icon {
  flex-shrink: 0;
  color: var(--td-brand-color);
}

.create-tenant-dialog-header-title {
  font: inherit;
}

.create-tenant-tip {
  margin: 0 0 16px;
  font-size: var(--app-text-md);
  line-height: 1.55;
  color: var(--td-text-color-secondary);
}
</style>
