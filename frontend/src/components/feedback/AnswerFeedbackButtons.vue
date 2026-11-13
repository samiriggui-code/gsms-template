<template>
  <span v-if="enabled" class="answer-feedback gs-ui">
    <GsTooltip :content="current?.rating === FEEDBACK_UP ? t('answerFeedback.remove') : t('answerFeedback.up')">
      <Button variant="outline" size="xs" class="rounded-full" :class="{ 'is-active': current?.rating === FEEDBACK_UP }"
        :aria-label="t('answerFeedback.up')" :aria-pressed="current?.rating === FEEDBACK_UP" :disabled="busy"
        @click.stop="toggleUp">
        <ChatActionIcon name="thumb-up" />
      </Button>
    </GsTooltip>
    <GsTooltip :content="t('answerFeedback.down')">
      <Button variant="outline" size="xs" class="rounded-full" :class="{ 'is-active': current?.rating === FEEDBACK_DOWN }"
        :aria-label="t('answerFeedback.down')" :aria-pressed="current?.rating === FEEDBACK_DOWN" :disabled="busy"
        @click.stop="openDown">
        <ChatActionIcon name="thumb-down" />
      </Button>
    </GsTooltip>
    <Dialog v-model:open="dialogVisible">
      <DialogContent class="gs-ui sm:max-w-[560px]">
        <DialogHeader>
          <DialogTitle>{{ t('answerFeedback.dialogTitle') }}</DialogTitle>
        </DialogHeader>
        <div class="answer-feedback__form">
          <label>{{ t('answerFeedback.commentLabel') }}</label>
          <Textarea v-model="comment" :maxlength="MAX_FEEDBACK_COMMENT" rows="2"
            :placeholder="t('answerFeedback.commentPlaceholder')" class="max-h-[126px]" />
          <label>{{ t('answerFeedback.correctedLabel') }}</label>
          <Textarea v-model="corrected" :maxlength="MAX_FEEDBACK_ANSWER" rows="3"
            :placeholder="t('answerFeedback.correctedPlaceholder')" class="max-h-[236px]" />
          <p class="answer-feedback__hint">{{ t('answerFeedback.correctedHint') }}</p>
          <Button v-if="current?.rating === FEEDBACK_DOWN" variant="ghost" size="sm"
            class="self-start text-destructive hover:text-destructive" :disabled="busy" @click="removeRating">
            {{ t('answerFeedback.remove') }}
          </Button>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="dialogVisible = false">{{ t('answerFeedback.cancel') }}</Button>
          <Button :disabled="busy" @click="sendDown">
            <Spinner v-if="busy" />
            {{ t('answerFeedback.send') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </span>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Textarea } from '@/components/ui/textarea'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ChatActionIcon from '@/components/ChatActionIcon.vue'
import { useAnswerFeedback } from '@/composables/useAnswerFeedback'
import { FEEDBACK_DOWN, FEEDBACK_UP, MAX_FEEDBACK_ANSWER, MAX_FEEDBACK_COMMENT } from '@/config/messageFeedback'

const props = defineProps<{
  sessionId: string
  // Id of the saved assistant message. Empty while the answer is streaming.
  messageId: string
}>()

const { t } = useI18n()
const feedback = useAnswerFeedback(() => props.sessionId)

const enabled = computed(() => !!props.sessionId && !!props.messageId)
const current = computed(() => feedback.ratingOf(props.messageId))
const busy = ref(false)
const dialogVisible = ref(false)
const comment = ref('')
const corrected = ref('')

const load = () => { if (enabled.value) void feedback.ensureLoaded() }
onMounted(load)
watch(() => props.sessionId, load)

const fail = (error: any) => {
  toast.error(t('answerFeedback.failed', { message: error?.message || '' }))
}

const toggleUp = async () => {
  busy.value = true
  try {
    if (current.value?.rating === FEEDBACK_UP) {
      await feedback.remove(props.messageId)
    } else {
      await feedback.rate(props.messageId, { rating: FEEDBACK_UP })
      toast.success(t('answerFeedback.saved'))
    }
  } catch (error: any) {
    fail(error)
  } finally {
    busy.value = false
  }
}

const openDown = () => {
  const fb = current.value
  comment.value = fb?.rating === FEEDBACK_DOWN ? fb.comment || '' : ''
  corrected.value = fb?.rating === FEEDBACK_DOWN ? fb.corrected_answer || '' : ''
  dialogVisible.value = true
}

const sendDown = async () => {
  busy.value = true
  try {
    await feedback.rate(props.messageId, {
      rating: FEEDBACK_DOWN, comment: comment.value.trim(), corrected_answer: corrected.value.trim(),
    })
    dialogVisible.value = false
    toast.success(t('answerFeedback.saved'))
  } catch (error: any) {
    fail(error)
  } finally {
    busy.value = false
  }
}

const removeRating = async () => {
  busy.value = true
  try {
    await feedback.remove(props.messageId)
    dialogVisible.value = false
    toast.success(t('answerFeedback.removed'))
  } catch (error: any) {
    fail(error)
  } finally {
    busy.value = false
  }
}
</script>

<style lang="less" scoped>
.answer-feedback {
  display: inline-flex;
  gap: inherit;
  align-items: center;
}

.is-active {
  color: var(--td-brand-color);
  border-color: var(--td-brand-color);
}

.answer-feedback__form {
  display: flex;
  flex-direction: column;
  gap: 8px;

  label {
    font-size: var(--app-text-md);
    font-weight: 500;
    color: var(--td-text-color-primary);
  }
}

.answer-feedback__hint {
  margin: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}
</style>
