<script setup lang="ts">
/** Hôte unique des confirmations (lib/confirm.ts), monté dans App.vue. */
import { useI18n } from 'vue-i18n'
import {
  AlertDialog, AlertDialogContent, AlertDialogDescription, AlertDialogFooter,
  AlertDialogHeader, AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { acceptConfirm, confirmState, settleConfirm } from '@/lib/confirm'

const { t } = useI18n()

function onOpenChange(open: boolean) {
  if (!open && !confirmState.loading) settleConfirm(false)
}
</script>

<template>
  <AlertDialog :open="confirmState.open" @update:open="onOpenChange">
    <AlertDialogContent class="z-[3000]">
      <AlertDialogHeader>
        <AlertDialogTitle>{{ confirmState.title }}</AlertDialogTitle>
        <AlertDialogDescription v-if="confirmState.body" class="whitespace-pre-line">{{ confirmState.body }}</AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <Button variant="outline" :disabled="confirmState.loading" @click="settleConfirm(false)">
          {{ confirmState.cancelText || t('common.cancel') }}
        </Button>
        <Button
          :variant="confirmState.destructive ? 'destructive' : 'default'"
          :disabled="confirmState.loading"
          @click="acceptConfirm"
        >
          <Spinner v-if="confirmState.loading" />
          {{ confirmState.confirmText || t('common.confirm') }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
