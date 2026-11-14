<template>
  <div v-if="interactive" class="prompt-panel gs-ui" @click.stop>
    <div class="prompt-question">{{ question.question }}</div>

    <div v-if="options.length" class="prompt-options" role="listbox" :aria-multiselectable="multiSelect">
      <Button v-for="(option, index) in options" :key="option" variant="ghost" role="option"
        class="group h-auto w-full justify-start gap-2.5 whitespace-normal px-2 py-1.5 text-left font-normal aria-selected:bg-accent"
        :aria-selected="isSelected(option)" :disabled="submitting"
        @click="toggleOption(option)">
        <span class="inline-flex size-5 shrink-0 items-center justify-center rounded-sm bg-muted text-xs font-medium text-muted-foreground group-aria-selected:bg-primary group-aria-selected:text-primary-foreground">{{ optionKey(index) }}</span>
        <span class="min-w-0 flex-1 break-words">{{ option }}</span>
        <CheckIcon v-if="isSelected(option)" class="shrink-0 text-primary" />
      </Button>
    </div>

    <div v-for="field in fields" :key="field.name" class="ask-field">
      <label :id="`${pendingId}-${field.name}-label`" class="ask-field-label">
        {{ field.label || field.name }}<span v-if="field.required" class="ask-required">*</span>
      </label>
      <NumberField v-if="field.type === 'number'" :model-value="values[field.name] as number | null | undefined"
        @update:model-value="(value: number | undefined) => (values[field.name] = value)" :disabled="submitting" class="ask-number">
        <NumberFieldContent>
          <NumberFieldInput class="ask-input" />
        </NumberFieldContent>
      </NumberField>
      <div v-else-if="field.type === 'multiselect'" class="ask-field-options" role="group"
        :aria-labelledby="`${pendingId}-${field.name}-label`">
        <label v-for="option in field.options || []" :key="option"
          class="flex min-w-0 cursor-pointer items-center gap-2 rounded-md border border-border bg-background px-2.5 py-2 text-[13px] leading-normal text-foreground transition-colors hover:bg-accent has-[[data-state=checked]]:bg-muted has-[:disabled]:cursor-not-allowed has-[:disabled]:opacity-50">
          <Checkbox :model-value="fieldHasOption(field.name, option)" :disabled="submitting"
            @update:model-value="toggleFieldOption(field.name, option)" />
          <span class="min-w-0 [overflow-wrap:anywhere]">{{ option }}</span>
        </label>
      </div>
      <GsSelect v-else-if="field.type === 'select'" :model-value="values[field.name] as string | undefined"
        @update:model-value="(value) => (values[field.name] = value)"
        :options="(field.options || []).map((option) => ({ label: option, value: option }))"
        :disabled="submitting" size="sm" clearable
        :placeholder="$t('agentStream.askUser.selectPlaceholder')" />
      <Input v-else :model-value="values[field.name] as string | undefined"
        @update:model-value="(value) => (values[field.name] = value)" :disabled="submitting" :maxlength="maxTextLen"
        class="ask-input" />
    </div>

    <Textarea v-if="acceptsText" v-model="text" class="ask-text ask-input" :disabled="submitting" :maxlength="maxTextLen"
      :rows="1"
      :placeholder="freeTextOnly ? $t('agentStream.askUser.textPlaceholder') : $t('agentStream.askUser.otherPlaceholder')" />

    <div class="prompt-footer">
      <div class="prompt-footer-meta">
        <span v-if="parked" class="action-timer">{{ parkedText }}</span>
        <span v-else-if="secondsLeft >= 0" class="action-timer" :class="timerClass">{{ countdownText }}</span>
      </div>
      <div class="prompt-footer-actions">
        <Button variant="ghost" size="sm" class="h-7 font-normal text-muted-foreground" :disabled="submitting" @click="submit(true)">
          {{ $t('agentStream.askUser.decline') }}
        </Button>
        <Button size="sm" class="h-7 gap-0 font-normal" :disabled="submitting || !canSubmit" @click="submit(false)">
          {{ $t('agentStream.askUser.submit') }}<span class="ml-1.5 text-xs opacity-75" aria-hidden="true">↵</span>
        </Button>
      </div>
    </div>
  </div>

  <div v-else class="action-card interaction-inline ask-inline gs-ui" :class="{ 'action-pending': open }">
    <div class="action-header no-results">
      <div class="action-title">
        <ChatTimelineIcon class="action-title-icon" :name="headerIcon" :active="open" />
        <span class="action-name">{{ $t('agentStream.askUser.title') }}</span>
        <span class="ask-status" role="status">
          {{ awaitingInDock ? $t('agentStream.promptDock.waiting') : statusLine }}
        </span>
        <Button v-if="awaitingInDock" variant="link" class="h-auto p-0 text-[13px] font-normal" @click.stop="dock?.focus(pendingId)">
          {{ $t('agentStream.promptDock.handle') }}
        </Button>
      </div>
    </div>

    <div class="ask-question">{{ question.question }}</div>

    <div v-if="answerSummary" class="ask-answer">
      <span class="ask-answer-label">{{ $t('agentStream.askUser.answerLabel') }}</span>
      <div class="ask-answer-text">{{ answerSummary }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { NumberField, NumberFieldContent, NumberFieldInput } from '@/components/ui/number-field'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'vue-sonner'
import ChatTimelineIcon from '@/components/ChatTimelineIcon.vue'
import { computed, inject, reactive, ref } from 'vue'
import { CheckIcon } from '@lucide/vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import { useI18n } from 'vue-i18n'
import { resolveAgentPrompt } from '@/api/mcp-service'
import { resolveEmbedAgentPrompt } from '@/api/embed'
import { resumeSuspendedRunKey } from '@/utils/suspendedRun'
import { usePromptCountdown } from '@/composables/usePromptCountdown'
import { markPromptSubmitted, promptSubmission, usePromptDock } from '@/composables/usePromptDock'
import { buildAskUserResponse, canSubmitAskUser, summarizeAskUserAnswer, type AskUserQuestion } from '@/utils/askUser'
import { isSubmitKey, isTextEntry, optionIndexForKey, optionKey } from '@/utils/promptKeys'

const props = defineProps<{
  pendingId: string
  // dock: the answer form, shown above the composer. inline: the timeline row.
  variant?: 'dock' | 'inline'
  request?: AskUserQuestion
  timeoutSeconds?: number
  hotWaitSeconds?: number
  suspendable?: boolean
  suspended?: boolean
  expiresAt?: string
  requestedAt?: number
  resolved?: boolean
  answered?: boolean
  response?: Record<string, unknown>
  resolveReason?: string
  timedOut?: boolean
  canceled?: boolean
  abandoned?: boolean
  embeddedMode?: boolean
  embedChannelId?: string
  embedToken?: string
  embedSessionId?: string
  embedSessionSig?: string
  embedVisitorId?: string
}>()

const { t } = useI18n()
const resumeSuspendedRun = inject(resumeSuspendedRunKey, undefined)
const dock = usePromptDock()
const { parked, secondsLeft, timerClass, countdownText, parkedText } = usePromptCountdown(props)

const maxTextLen = 4000
const question = computed<AskUserQuestion>(() => props.request || { question: '' })
const options = computed(() => question.value.options || [])
const fields = computed(() => question.value.fields || [])
const multiSelect = computed(() => Boolean(question.value.multi_select))
const freeTextOnly = computed(() => !options.value.length && !fields.value.length)
const acceptsText = computed(() => freeTextOnly.value || Boolean(question.value.allow_free_text))

const submission = computed(() => promptSubmission(props.pendingId))
const open = computed(() => !props.resolved && !submission.value)
// Without a dock (a view that does not provide one) the row stays answerable.
const interactive = computed(() => open.value && (props.variant === 'dock' || !dock))
const awaitingInDock = computed(() => open.value && props.variant !== 'dock' && Boolean(dock?.isDocked(props.pendingId)))

const selectedOne = ref('')
const selectedMany = ref<string[]>([])
const values = reactive<Record<string, unknown>>({})
const text = ref('')
const submitting = ref(false)

const fieldHasOption = (name: string, option: string) =>
  Array.isArray(values[name]) && (values[name] as string[]).includes(option)

const toggleFieldOption = (name: string, option: string) => {
  if (submitting.value) return
  const selected = Array.isArray(values[name]) ? values[name] as string[] : []
  values[name] = selected.includes(option)
    ? selected.filter(value => value !== option)
    : [...selected, option]
}

const isSelected = (option: string) =>
  multiSelect.value ? selectedMany.value.includes(option) : selectedOne.value === option

const toggleOption = (option: string) => {
  if (submitting.value) return
  if (!multiSelect.value) {
    selectedOne.value = selectedOne.value === option ? '' : option
    return
  }
  selectedMany.value = selectedMany.value.includes(option)
    ? selectedMany.value.filter((o) => o !== option)
    : [...selectedMany.value, option]
}

const draft = () => buildAskUserResponse(question.value, {
  selected: multiSelect.value ? selectedMany.value : (selectedOne.value ? [selectedOne.value] : []),
  values,
  text: text.value,
})
const canSubmit = computed(() => canSubmitAskUser(question.value, draft()))

const headerIcon = computed(() => {
  if (!props.resolved) return 'help-circle'
  return props.answered ? 'check-circle' : 'minus-circle'
})

const statusLine = computed(() => {
  if (!props.resolved) {
    if (submission.value?.declined) return t('agentStream.askUser.declinedTag')
    if (submission.value) return t('agentStream.askUser.submitted')
    return t('agentStream.askUser.unansweredTag')
  }
  if (props.abandoned) return t('agentStream.toolApproval.abandonedTag')
  if (props.answered) return t('agentStream.askUser.answeredTag')
  if (props.timedOut) return t('agentStream.askUser.timedOutTag')
  if (props.canceled) return t('agentStream.askUser.canceledTag')
  if (props.resolveReason?.includes('declined')) return t('agentStream.askUser.declinedTag')
  return t('agentStream.askUser.unansweredTag')
})

const answerSummary = computed(() => {
  const answer = props.resolved ? props.response : submission.value
  if (!answer || answer.declined) return ''
  return summarizeAskUserAnswer(question.value, answer)
})

const embedTarget = () =>
  props.embeddedMode && props.embedChannelId && props.embedToken && props.embedSessionId
  && props.embedSessionSig && props.embedVisitorId

const submit = async (decline: boolean) => {
  if (!open.value || submitting.value) return
  if (!decline && !canSubmit.value) return
  const response = decline ? { declined: true } : draft()
  submitting.value = true
  try {
    const { resumed } = await (embedTarget()
      ? resolveEmbedAgentPrompt(
        props.embedChannelId!, props.embedToken!, props.embedSessionId!, props.embedSessionSig!,
        props.embedVisitorId!, props.pendingId, 'ask_user', response,
      )
      : resolveAgentPrompt(props.pendingId, 'ask_user', response))
    markPromptSubmitted(props.pendingId, response)
    if (resumed) resumeSuspendedRun?.(props.pendingId)
  } catch (e: any) {
    const msg = e?.response?.data?.error?.message || e?.error?.message || e?.message
      || t('agentStream.askUser.submitFailed')
    toast.error(msg)
  } finally {
    submitting.value = false
  }
}

/** Keyboard shortcuts while docked: a letter picks an option, Enter submits. */
const handleKey = (e: KeyboardEvent): boolean => {
  if (!interactive.value) return false
  const target = e.target as HTMLElement | null
  if (isSubmitKey(e)) {
    // Enter inside a select picks from its dropdown.
    if (target?.closest('[data-slot="select-trigger"], [data-slot="select-content"]')) return false
    void submit(false)
    return true
  }
  if (isTextEntry(target) || e.metaKey || e.ctrlKey || e.altKey) return false
  const index = optionIndexForKey(e.key)
  if (index < 0 || index >= options.value.length) return false
  toggleOption(options.value[index])
  return true
}

defineExpose({ handleKey })
</script>

<style scoped lang="less">
@import './agent-interaction-card.less';

.ask-inline {
  min-width: 0;

  .action-title {
    column-gap: 8px;
    row-gap: 4px;
  }

  .action-name {
    font-size: var(--agent-step-summary-size, 13px);
  }
}

.ask-status {
  padding: 1px 6px;
  border-radius: var(--app-radius-sm, 4px);
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-xs, 12px);
  line-height: 1.5;
}

.ask-question {
  margin-top: 6px;
  font-size: var(--agent-step-summary-size, 13px);
  line-height: 1.65;
  color: var(--td-text-color-secondary);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.ask-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ask-field-label {
  font-size: var(--agent-step-summary-size, 13px);
  line-height: 1.55;
  color: var(--td-text-color-secondary);
}

.ask-number {
  width: 100%;
}

.ask-field-options {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 150px), 1fr));
  gap: 6px;
  max-height: 200px;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 2px;
}

// Filled, borderless fields, like the option rows and argument editor of the
// other prompts in the dock.
.ask-input,
.ask-field :deep([data-slot='select-trigger']) {
  min-height: 32px;
  height: auto;
  border-color: transparent;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  box-shadow: none;
  font-size: var(--agent-step-summary-size, 13px);
  transition: background var(--app-motion-fast) ease, border-color var(--app-motion-fast) ease;

  &:hover:not(:disabled):not(:focus) {
    border-color: transparent;
    background: var(--td-bg-color-secondarycontainer-hover);
  }

  &:focus,
  &:focus-visible {
    border-color: color-mix(in srgb, var(--td-brand-color) 45%, var(--td-component-stroke));
    background: var(--td-bg-color-container);
    box-shadow: none;
  }

  &::placeholder {
    color: var(--td-text-color-placeholder);
  }
}

// Saisie libre : hauteur auto de 1 à 6 lignes, comme l'ancien autosize.
.ask-text {
  min-height: 32px;
  max-height: calc(6 * 1.5em + 16px);
}

.ask-answer {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 10px;
  padding: 10px 12px;
  border-radius: var(--app-radius-md, 8px);
  background: var(--td-bg-color-secondarycontainer);
}

.ask-answer-label {
  font-size: var(--app-text-xs, 12px);
  line-height: 1.5;
  color: var(--td-text-color-secondary);
}

.ask-answer-text {
  font-size: var(--agent-step-text-size, 14px);
  line-height: 1.6;
  color: var(--td-text-color-primary);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.ask-required {
  margin-left: 2px;
  color: var(--td-error-color);
}
</style>
