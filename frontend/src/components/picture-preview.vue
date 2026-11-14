<script setup lang="ts">
/** Aperçu d'une image en grand (remplace le t-image-viewer de TDesign). */
import { useI18n } from 'vue-i18n'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'

const props = defineProps(['reviewImg', 'reviewUrl'])
const emit = defineEmits(['closePreImg'])
const { t } = useI18n()
const close = () => {
    emit('closePreImg')
}
const onOpenChange = (open: boolean) => {
    if (!open) close()
}
</script>
<template>
    <Dialog :open="!!reviewImg" @update:open="onOpenChange">
        <DialogContent :mobile-sheet="false" class="gs-ui w-auto max-w-[95vw] border-0 bg-transparent p-0 shadow-none sm:max-w-[95vw]">
            <DialogTitle class="sr-only">{{ t('common.preview') }}</DialogTitle>
            <img v-if="reviewUrl" :src="reviewUrl" alt="" class="max-h-[90vh] max-w-[95vw] rounded-md object-contain" />
        </DialogContent>
    </Dialog>
</template>
<style scoped lang="less"></style>
