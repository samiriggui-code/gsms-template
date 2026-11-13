<template>
  <Select :model-value="modelValue || undefined" :disabled="loading"
    @update:model-value="(v) => $emit('update:modelValue', String(v ?? ''))">
    <SelectTrigger class="share-org-select gs-ui w-full">
      <Spinner v-if="loading" />
      <SelectValue :placeholder="placeholder || $t('organization.share.selectOrgPlaceholder')">
        {{ organizations.find((o) => o.id === modelValue)?.name }}
      </SelectValue>
    </SelectTrigger>
    <SelectContent class="share-org-select-popup">
      <SelectItem v-for="org in organizations" :key="org.id" :value="org.id">
        <div class="share-org-option">
          <SpaceAvatar :name="org.name" :avatar="org.avatar" size="small" />
          <span class="share-org-option-name">{{ org.name }}</span>
          <span v-if="roleLabel(org)" class="share-org-option-role">{{ roleLabel(org) }}</span>
        </div>
      </SelectItem>
    </SelectContent>
  </Select>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Organization } from '@/api/organization'
import SpaceAvatar from '@/components/SpaceAvatar.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'

defineProps<{
  modelValue: string
  organizations: Organization[]
  loading?: boolean
  placeholder?: string
}>()

defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()

function roleLabel(org: Organization) {
  if (org.is_owner) return t('organization.owner')
  if (org.my_role) return t(`organization.role.${org.my_role}`)
  return ''
}
</script>

<style scoped lang="less">
.share-org-select {
  width: 100%;
}
</style>
