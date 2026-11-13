<template>
  <Dialog :open="visible" @update:open="(v) => { if (!v) close() }">
    <DialogContent :show-close-button="false"
      :class="['pk-action-dialog gs-ui flex max-h-[calc(100dvh-48px)] flex-col gap-0 p-0', danger && 'pk-action-dialog--danger',
               fullScreen && 'pk-action-dialog--full h-dvh max-h-none w-screen max-w-none rounded-none']"
      :style="fullScreen ? undefined : { width: dialogWidth, maxWidth: dialogWidth }"
      @interact-outside="(e) => { if (submitting || danger) e.preventDefault() }"
      @escape-key-down="(e) => { if (submitting) e.preventDefault() }">
      <DialogHeader class="shrink-0 border-b px-6 py-4">
        <DialogTitle class="ad-head">
          <span class="ad-head__icon" :class="{ 'is-danger': danger }" aria-hidden="true"><AppIcon :name="headIcon" /></span>
          <span class="ad-head__title">{{ title }}</span>
        </DialogTitle>
        <DialogDescription class="sr-only">{{ intro || title }}</DialogDescription>
      </DialogHeader>
      <div class="action-dialog min-h-0 flex-1 overflow-y-auto px-6 py-4">
        <p v-if="intro" class="action-dialog__intro">{{ intro }}</p>
        <div v-if="danger" class="ad-warning" role="note">
          <AppIcon name="error-triangle" class="ad-warning__icon" />
          <div>
            <strong class="ad-warning__title">{{ t('pageKit.critique.attention') }}</strong>
            <p class="ad-warning__text">{{ consequence || t('pageKit.critique.consequenceDefaut') }}</p>
          </div>
        </div>
        <div ref="refusalBox"><PkRefusal v-if="error" :error="error" inline /></div>
        <form v-if="normalizedFields.length" class="ad-fields" :class="{ 'ad-fields--grouped': grouped }" @submit.prevent>
          <component :is="g.section ? 'fieldset' : 'div'" v-for="(g, gi) in groups" :key="gi" class="ad-group">
            <legend v-if="g.section" class="ad-group__title">{{ g.section }}</legend>
            <div class="ad-grid">
              <template v-for="f in g.fields" :key="f.name">
                <div v-if="shown(f)" class="ad-item"
                  :class="{ 'ad-half': f.half, 'ad-quarter': f.quarter, 'ad-full': !f.half && !f.quarter }">
                  <Label :for="fieldId(f)" class="ad-item__label">
                    {{ f.label }}<span v-if="isRequired(f)" class="text-destructive" aria-hidden="true"> *</span>
                  </Label>
                  <Input v-if="f.type === 'date'" :id="fieldId(f)" v-model="values[f.name]" type="date"
                    :placeholder="f.placeholder || t('pageKit.commun.formatDate')" />
                  <Textarea v-else-if="f.type === 'textarea'" :id="fieldId(f)" v-model="values[f.name]" :maxlength="f.maxlength"
                    :placeholder="f.placeholder ?? ''" rows="2" class="max-h-60" />
                  <Input v-else-if="f.type === 'number'" :id="fieldId(f)" v-model.number="values[f.name]" type="number" />
                  <div v-else-if="f.type === 'select'" class="flex items-center gap-1">
                    <Select :model-value="optionKey(f, values[f.name])"
                      @update:model-value="(v) => (values[f.name] = optionValue(f, v))">
                      <SelectTrigger :id="fieldId(f)" class="w-full">
                        <SelectValue :placeholder="f.placeholder || t('pageKit.commun.choisir')" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem v-for="(o, oi) in f.options" :key="oi" :value="String(oi)">{{ o.label }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <Button v-if="values[f.name] !== undefined && values[f.name] !== null && values[f.name] !== ''"
                      type="button" variant="ghost" size="icon-sm" :aria-label="t('common.clear')"
                      @click="values[f.name] = undefined">
                      <XIcon />
                    </Button>
                  </div>
                  <RadioGroup v-else-if="f.type === 'radio'" :id="fieldId(f)" :model-value="optionKey(f, values[f.name])"
                    class="action-dialog__radios" @update:model-value="(v) => (values[f.name] = optionValue(f, v))">
                    <Label v-for="(o, oi) in f.options" :key="oi" class="flex items-center gap-2 font-normal">
                      <RadioGroupItem :value="String(oi)" />{{ o.label }}
                    </Label>
                  </RadioGroup>
                  <Switch v-else-if="f.type === 'switch'" :id="fieldId(f)" v-model="values[f.name]" />
                  <div v-else-if="f.type === 'checkboxes'" :id="fieldId(f)" class="action-dialog__radios">
                    <Label v-for="(o, oi) in f.options" :key="oi" class="flex items-center gap-2 font-normal">
                      <Checkbox :model-value="(values[f.name] || []).includes(o.value)"
                        @update:model-value="(v) => toggleOption(f, o.value, v === true)" />{{ o.label }}
                    </Label>
                  </div>
                  <Input v-else :id="fieldId(f)" v-model="values[f.name]" :maxlength="f.maxlength" :placeholder="f.placeholder ?? ''"
                    :type="f.inputType" :autocomplete="f.autocomplete" />
                  <p v-if="f.help" class="ad-item__help">{{ f.help }}</p>
                </div>
              </template>
            </div>
          </component>
        </form>
        <slot />
        <div v-if="confirmText" class="ad-retype">
          <label :for="retypeId" class="ad-retype__label">
            {{ t('pageKit.critique.ressaisir') }} <strong class="ad-retype__expected">{{ confirmText }}</strong>
          </label>
          <Input :id="retypeId" v-model="typed" :aria-invalid="typed && !typedOk ? true : undefined" autocomplete="off"
            spellcheck="false" :aria-describedby="`${retypeId}-hint`" />
          <span :id="`${retypeId}-hint`" class="ad-retype__hint">{{ t('pageKit.critique.ressaisirAide') }}</span>
        </div>
      </div>
      <DialogFooter class="ad-foot shrink-0 border-t px-6 py-3">
        <Button variant="outline" :disabled="submitting" @click="close">{{ danger ? t('pageKit.critique.renoncer') : t('pageKit.commun.annuler') }}</Button>
        <Button :variant="danger ? 'destructive' : 'default'" :disabled="submitting || !typedOk" @click="submit">
          <Spinner v-if="submitting" />
          {{ confirmLabel || t('pageKit.commun.enregistrer') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
/**
 * Formulaire d'action générique : les champs sont ceux que l'API demande (`a_saisir`) ou que la route attend ;
 * aucune règle n'est vérifiée ici, l'API répond (refus motivé ou saisie incomplète) et le message s'affiche.
 *
 * `danger` en fait une confirmation critique : bandeau d'avertissement (conséquence fournie par l'API ou texte fixe
 * sobre), bouton rouge et ressaisie facultative d'une référence (`confirmText`).
 * Plein écran sous 480 px, pied de dialogue toujours visible.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { XIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import PkRefusal from './PkRefusal.vue'
import { useI18n } from 'vue-i18n'

export interface ActionField {
  name: string
  label?: string
  /** `switch` : booléen. Pas de champ photo : le téléversement n'existe pas encore dans l'API Go. */
  type?: 'text' | 'textarea' | 'date' | 'number' | 'select' | 'radio' | 'switch' | 'checkboxes'
  options?: { label: string; value: string | number | boolean }[]
  initial?: unknown
  /**
   * Saisie indispensable à la route : un champ vide n'est pas envoyé, le formulaire le signale. Une fonction suit les
   * autres saisies (ex. fonction affichée si la personne est présentée sur le site) ; c'est un confort, l'API tranche.
   */
  required?: boolean | ((values: Record<string, any>) => boolean)
  /** Groupe du formulaire (titre de section) ; les champs consécutifs du même groupe sont réunis. */
  section?: string
  /** Demi-largeur à partir de 600 px (deux champs par ligne). */
  half?: boolean
  /** Quart de largeur dans un formulaire large (quatre petits champs par ligne : durée, tarif, date…). */
  quarter?: boolean
  help?: string
  placeholder?: string
  maxlength?: number
  inputType?: 'text' | 'email' | 'tel' | 'url'
  autocomplete?: string
  /** Champ affiché selon les autres saisies ; masqué, il est envoyé vide s'il avait une valeur à l'ouverture. */
  show?: (values: Record<string, any>) => boolean
}

const props = withDefaults(defineProps<{
  visible: boolean
  title: string
  fields?: (ActionField | string)[]
  confirmLabel?: string
  intro?: string
  danger?: boolean
  /** Conséquence rappelée dans le bandeau (texte de l'API s'il existe, sinon texte fixe exact). */
  consequence?: string
  /** Référence à ressaisir avant de confirmer (opérations les plus graves). */
  confirmText?: string
  icon?: string
  width?: string
  run: (values: Record<string, any>) => Promise<unknown>
}>(), { fields: () => [], confirmLabel: '', intro: '', danger: false, consequence: '', confirmText: '', icon: '',
  width: '' })
const emit = defineEmits<{ 'update:visible': [boolean]; done: [unknown] }>()
const { t } = useI18n()

const TEXTAREAS = new Set(['motif', 'synthese', 'conclusion', 'commentaire', 'plan', 'cause', 'message'])

const normalizedFields = computed<ActionField[]>(() => props.fields.map((f) => {
  const field = typeof f === 'string' ? { name: f } : f
  const type = field.type ?? (field.name === 'date' ? 'date' : TEXTAREAS.has(field.name) ? 'textarea' : 'text')
  return { ...field, type, label: field.label ?? field.name }
}))

// Groupes consécutifs (titre de section) ; un formulaire sans section garde son rendu d'une seule colonne.
const grouped = computed(() => normalizedFields.value.some((f) => f.section))
const groups = computed(() => {
  const out: { section: string; fields: ActionField[] }[] = []
  for (const f of normalizedFields.value) {
    const last = out[out.length - 1]
    if (last && last.section === (f.section ?? '')) last.fields.push(f)
    else out.push({ section: f.section ?? '', fields: [f] })
  }
  return out
})
// Formulaire à sections : large (sections en ligne, titre à gauche) ; sinon étroit. Une largeur donnée l'emporte.
const dialogWidth = computed(() => props.width
  || (grouped.value ? 'min(1080px, calc(100vw - 32px))' : 'min(560px, calc(100vw - 32px))'))
// Champs à choix : les composants shadcn veulent des valeurs texte, on passe par la position de l'option.
const fieldId = (f: ActionField) => `${retypeId}-${f.name}`
const optionKey = (f: ActionField, v: unknown) => {
  const i = (f.options ?? []).findIndex((o) => o.value === v)
  return i < 0 ? undefined : String(i)
}
const optionValue = (f: ActionField, key: unknown) => (f.options ?? [])[Number(key)]?.value
function toggleOption(f: ActionField, v: string | number | boolean, on: boolean) {
  const list: unknown[] = Array.isArray(values[f.name]) ? [...values[f.name]] : []
  const i = list.indexOf(v)
  if (on && i < 0) list.push(v)
  if (!on && i >= 0) list.splice(i, 1)
  values[f.name] = list
}
const shown = (f: ActionField) => !f.show || f.show(values)
const isRequired = (f: ActionField) => shown(f) && (typeof f.required === 'function' ? f.required(values) : !!f.required)

/** Refus de validation (422) : les noms de champs de l'API deviennent les libellés du formulaire. */
function readable(e: unknown): unknown {
  const err = e as { status?: unknown; message?: unknown } | null
  if (!err || err.status !== 422 || typeof err.message !== 'string') return e
  const labels = new Map(normalizedFields.value.map((f) => [f.name, (f.label ?? f.name).replace(/\s*\*$/, '')]))
  const message = err.message.split(' ; ').map((part) => {
    const m = /^([a-z_]+)(?:\.[^ ]+)? : (.*)$/.exec(part)
    const label = m && labels.get(m[1]!)
    if (!label) return part
    // « code postal : 5 chiffres attendus » : le libellé n'est pas répété s'il ouvre déjà le message de l'API.
    let text = m![2]!.replace(/^Value error, /, '')
    if (text.toLowerCase().startsWith(`${label.toLowerCase()} : `)) text = text.slice(label.length + 3)
    return `${label} : ${text}`
  }).join(' ; ')
  return { ...(e as object), message }
}

const headIcon = computed(() => props.icon || (props.danger ? 'error-circle' : 'edit-1'))
const values = reactive<Record<string, any>>({})
const error = ref<unknown>(null)
const refusalBox = ref<HTMLElement | null>(null)
const submitting = ref(false)
const typed = ref('')
const retypeId = `ad-retype-${Math.random().toString(36).slice(2, 9)}`
const norm = (s: string) => s.normalize('NFC').trim().toLowerCase()
const typedOk = computed(() => !props.confirmText || norm(typed.value) === norm(props.confirmText))

// Plein écran sur téléphone (< 480 px).
const narrow = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia('(max-width: 479.98px)') : null
const fullScreen = ref(!!narrow?.matches)
const onNarrow = (e: MediaQueryListEvent) => { fullScreen.value = e.matches }
onMounted(() => narrow?.addEventListener?.('change', onNarrow))
onBeforeUnmount(() => narrow?.removeEventListener?.('change', onNarrow))

watch(() => props.visible, (v) => {
  if (!v) return
  error.value = null
  typed.value = ''
  for (const k of Object.keys(values)) delete values[k]
  for (const f of normalizedFields.value) {
    values[f.name] = f.initial ?? (f.type === 'number' ? undefined : f.type === 'switch' ? false
      : f.type === 'checkboxes' ? [] : '')
  }
}, { immediate: true })

function close() {
  if (!submitting.value) emit('update:visible', false)
}

async function submit() {
  if (!typedOk.value || submitting.value) return
  submitting.value = true
  error.value = null
  try {
    const missing = normalizedFields.value.filter((f) => isRequired(f) && [undefined, null, ''].includes(values[f.name]))
    if (missing.length) throw new Error(t('pageKit.commun.champsRequis', { champs: missing.map((f) => f.label).join(', ') }))
    const payload: Record<string, any> = {}
    for (const f of normalizedFields.value) {
      const v = shown(f) ? values[f.name] : undefined
      if (v !== '' && v !== undefined && v !== null) payload[f.name] = v
      // Valeur présente à l'ouverture puis effacée : on l'envoie vide (modification d'une fiche existante).
      else if (f.initial !== undefined && f.initial !== null && f.initial !== '') payload[f.name] = null
    }
    const result = await props.run(payload)
    emit('done', result)
    emit('update:visible', false)
  } catch (e) {
    error.value = readable(e)
    // Sur téléphone le formulaire défile : le motif du refus doit être vu, pas resté en haut hors de l'écran.
    void nextTick(() => refusalBox.value?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped lang="less">
.ad-head { display: flex; align-items: center; gap: 10px; min-width: 0; }
.ad-head__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-xl);
  &.is-danger { background: var(--td-error-color-light); color: var(--td-error-color); }
}
.ad-head__title { min-width: 0; font-size: var(--app-text-lg); font-weight: 600; line-height: 22px; overflow-wrap: anywhere; }
.action-dialog__intro {
  margin: 0 0 12px;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-md);
  line-height: 20px;
}
.ad-warning {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  margin: 0 0 14px;
  padding: 10px 12px;
  border: 1px solid color-mix(in srgb, var(--td-error-color) 35%, transparent);
  border-left-width: 4px;
  border-radius: var(--app-radius-sm);
  background: var(--td-error-color-light);
  color: var(--td-text-color-primary);
}
.ad-warning__icon { flex-shrink: 0; margin-top: 2px; color: var(--td-error-color); font-size: var(--app-text-xl); }
.ad-warning__title { display: block; font-size: var(--app-text-md); line-height: 20px; }
.ad-warning__text { margin: 2px 0 0; font-size: var(--app-text-md); line-height: 20px; overflow-wrap: anywhere; }
.ad-fields {
  padding: 12px 14px 2px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
}
.ad-retype {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 14px;
}
.ad-retype__label { color: var(--td-text-color-primary); font-size: var(--app-text-md); line-height: 20px; }
.ad-retype__expected { font-family: var(--app-font-family-mono); font-variant-numeric: tabular-nums; user-select: all; }
.ad-retype__hint { color: var(--td-text-color-secondary); font-size: var(--app-text-xs); line-height: 16px; }
.ad-group { min-width: 0; margin: 0; padding: 0; border: 0; }
.ad-group + .ad-group { margin-top: 4px; padding-top: 14px; border-top: 1px solid var(--td-component-stroke); }
// Titre flottant : la légende ne coupe plus la bordure du groupe (rendu natif d'un fieldset).
.ad-group__title {
  float: left;
  width: 100%;
  margin: 0 0 10px;
  padding: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}
.ad-grid { clear: both; display: grid; grid-template-columns: minmax(0, 1fr); column-gap: 14px; }
@media (min-width: 600px) {
  .ad-fields--grouped .ad-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ad-fields--grouped .ad-full { grid-column: 1 / -1; }
}
// Formulaire à sections, en largeur : chaque section sur une ligne, titre dans une colonne à gauche, champs à droite.
.ad-fields--grouped {
  container-type: inline-size;
  padding: 0;
  border: 0;
  background: none;
  .ad-group + .ad-group { margin-top: 0; padding-top: 20px; }
  .ad-group { padding-bottom: 8px; }
}
@container (min-width: 760px) {
  .ad-fields--grouped .ad-group { display: grid; grid-template-columns: 168px minmax(0, 1fr); column-gap: 28px; }
  // Titre collé en haut pendant le défilement : on sait toujours dans quelle section on saisit.
  .ad-fields--grouped .ad-group__title {
    grid-column: 1; align-self: start; position: sticky; top: 0; width: auto; margin: 0; padding-top: 2px;
    color: var(--td-text-color-primary);
  }
  .ad-fields--grouped .ad-grid { grid-column: 2; clear: none; grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .ad-fields--grouped .ad-quarter { grid-column: span 1; }
  .ad-fields--grouped .ad-half { grid-column: span 2; }
  .ad-fields--grouped .ad-full { grid-column: 1 / -1; }
}
.ad-item { display: flex; flex-direction: column; gap: 6px; margin-bottom: 12px; min-width: 0; }
.ad-item__label { font-weight: 500; }
.ad-item__help { margin: 0; color: var(--td-text-color-secondary); font-size: var(--app-text-xs); line-height: 16px; }
.action-dialog__radios { display: flex; flex-wrap: wrap; gap: 8px 16px; }
.ad-foot { display: flex; justify-content: flex-end; gap: 8px; flex-wrap: wrap; }
</style>

<style lang="less">
// Dialogue (téléporté sous <body>) : corps qui défile, pied toujours visible ; plein écran sur téléphone.
.pk-action-dialog { max-height: calc(100dvh / var(--app-zoom, 1) - 48px); }
.pk-action-dialog--full {
  max-height: none;
  .ad-foot { padding-bottom: calc(12px + env(safe-area-inset-bottom)); }
  .ad-foot button { flex: 1 1 0; }
}
</style>
