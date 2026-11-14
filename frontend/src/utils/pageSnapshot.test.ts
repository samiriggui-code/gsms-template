/**
 * L'Assistant lit les contrôles shadcn-vue / reka-ui de la page. Les contrôles sont rendus par les vraies
 * primitives reka-ui (rendu serveur Vue), avec les data-slot que leur donnent les composants de
 * src/components/ui, puis lus dans un DOM de test (src/test-utils/miniDom.ts).
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { createSSRApp, h, type VNode } from 'vue'
import { renderToString } from 'vue/server-renderer'
import {
  CheckboxRoot, Label, NumberFieldInput, NumberFieldRoot, RadioGroupItem, RadioGroupRoot, SelectRoot, SelectTrigger,
  SelectValue, SwitchRoot, SwitchThumb, TabsList, TabsRoot, TabsTrigger, TagsInputInput, TagsInputItem,
  TagsInputItemDelete, TagsInputItemText, TagsInputRoot, ToggleGroupItem, ToggleGroupRoot,
} from 'reka-ui'
import { installDom, type MiniElement } from '../test-utils/miniDom.ts'
import { currentLocation, currentView, snapshotPage } from './pageSnapshot.ts'

/** Renders vnodes on the server, as reka-ui renders them, and returns the HTML. */
async function render(content: () => VNode[]): Promise<string> {
  return renderToString(createSSRApp({ render: () => h('div', content()) }))
}

const select = (props: { id?: string; value?: string; placeholder: string; ariaLabel?: string }) =>
  h(SelectRoot, { modelValue: props.value }, () => [
    h(SelectTrigger, { 'data-slot': 'select-trigger', id: props.id, 'aria-label': props.ariaLabel ?? props.placeholder },
      () => h(SelectValue, { 'data-slot': 'select-value', placeholder: props.placeholder })),
  ])

/** A settings page with one of each control, laid out as the screens lay them out. */
async function settingsPage(): Promise<string> {
  const controls = await render(() => [
    h('h1', 'Paramètres'),
    h(TabsRoot, { modelValue: 'general' }, () => h(TabsList, () => [
      h(TabsTrigger, { value: 'general', 'data-slot': 'tabs-trigger' }, () => 'Général'),
      h(TabsTrigger, { value: 'advanced', 'data-slot': 'tabs-trigger' }, () => 'Avancé'),
    ])),
    h('div', { role: 'alert', 'data-slot': 'alert' }, [
      h('div', { 'data-slot': 'alert-title' }, 'Attention'),
      h('div', { 'data-slot': 'alert-description' }, 'Clé manquante'),
    ]),
    h('div', { role: 'group', 'data-slot': 'field' }, [
      h('label', { 'data-slot': 'field-label', for: 'kb-name' }, 'Nom'),
      h('input', { 'data-slot': 'input', id: 'kb-name', value: 'Base RH' }),
      h('div', { role: 'alert', 'data-slot': 'field-error' }, 'Nom trop court'),
    ]),
    h('div', { class: 'setting-row' }, [
      h('div', { class: 'setting-info' }, [
        h('label', 'Historique'),
        h('p', { class: 'desc' }, 'Garder les conversations pour les retrouver ensuite'),
      ]),
      h('div', { class: 'setting-control' }, [
        h(SwitchRoot, { 'data-slot': 'switch', modelValue: true }, () => h(SwitchThumb, { 'data-slot': 'switch-thumb' })),
      ]),
    ]),
    h('div', { class: 'form-item' }, [
      h('label', { class: 'form-label' }, 'Modèle'),
      // GsSelect: aria-label falls back to the placeholder.
      select({ id: 'model', value: '1', placeholder: 'Choisir un modèle' }),
    ]),
    h('div', { class: 'form-item' }, [
      h('label', { class: 'form-label' }, 'Langue'),
      select({ placeholder: 'Choisir une langue' }),
    ]),
    h('div', { class: 'flex items-center gap-2' }, [
      h(CheckboxRoot, { 'data-slot': 'checkbox', id: 'accept', modelValue: true }),
      h(Label, { 'data-slot': 'label', for: 'accept' }, () => 'Accepter les conditions'),
    ]),
    h('div', { class: 'form-item' }, [
      h('label', { class: 'form-label required' }, 'Type'),
      h(ToggleGroupRoot, { type: 'single', modelValue: 'faq', 'data-slot': 'toggle-group' }, () => [
        h(ToggleGroupItem, { value: 'document', 'data-slot': 'toggle-group-item' }, () => 'Document'),
        h(ToggleGroupItem, { value: 'faq', 'data-slot': 'toggle-group-item' }, () => 'FAQ'),
      ]),
    ]),
    h(RadioGroupRoot, { modelValue: 'local', 'data-slot': 'radio-group' }, () => [
      h('div', [h(RadioGroupItem, { value: 'local', id: 'src-local', 'data-slot': 'radio-group-item' }),
        h(Label, { for: 'src-local' }, () => 'Local')]),
      h('div', [h(RadioGroupItem, { value: 'remote', id: 'src-remote', 'data-slot': 'radio-group-item' }),
        h(Label, { for: 'src-remote' }, () => 'Distant')]),
    ]),
    h('div', { class: 'form-item' }, [
      h('label', { class: 'form-label' }, 'Taille des segments'),
      h(NumberFieldRoot, { modelValue: 512 }, () => h(NumberFieldInput, { 'data-slot': 'input' })),
    ]),
    h('div', { class: 'setting-control' }, [
      h(TagsInputRoot, { modelValue: ['a.example.com', 'b.example.com'] }, () => [
        h(TagsInputItem, { value: 'a.example.com' }, () => [h(TagsInputItemText), h(TagsInputItemDelete)]),
        h(TagsInputItem, { value: 'b.example.com' }, () => [h(TagsInputItemText), h(TagsInputItemDelete)]),
        h(TagsInputInput, { placeholder: 'Ajouter un domaine', 'aria-label': 'Liste blanche SSRF' }),
      ]),
    ]),
  ])
  // GsMultiSelect (ComboboxTrigger as-child on a div), as its template renders it.
  const multiSelect = `
    <div class="form-item"><label class="form-label">Étiquettes</label>
      <div role="combobox" tabindex="0" aria-label="Choisir" aria-disabled="false" aria-haspopup="listbox" aria-expanded="false">
        <span data-slot="badge"><span class="truncate">Alpha</span><button type="button" aria-label="Effacer"></button></span>
        <span data-slot="badge"><span class="truncate">Beta</span><button type="button" aria-label="Effacer"></button></span>
      </div>
    </div>`
  return `<main class="platform-route-outlet">${controls}${multiSelect}</main>
    <section aria-label="Notifications"><ol data-sonner-toaster>
      <li data-sonner-toast data-removed="false"><div data-content><div data-title>Enregistré</div><div data-description>Les paramètres sont à jour</div></div><button aria-label="Close toast"></button></li>
      <li data-sonner-toast data-removed="true"><div data-title>Ancien message</div></li>
    </ol></section>`
}

/**
 * Installs the page; the Select with a value shows that value's label, as SelectValue does in the
 * browser once its options are known (the server render only knows the placeholder).
 */
async function installSettingsPage(t: { after: (fn: () => void) => void }) {
  const html = await settingsPage()
  const dom = installDom(html, { pathname: '/settings', title: 'GSMS' })
  t.after(dom.restore)
  const value = dom.document.querySelector('#model [data-slot="select-value"]') as MiniElement
  value.textContent = 'Mistral Large'
  return dom
}

const lineOf = (snapshot: string, pattern: RegExp) => snapshot.split('\n').find(line => pattern.test(line.trim()))

test('pageSnapshot lit les contrôles shadcn-vue avec leurs libellés et leurs valeurs', async t => {
  await installSettingsPage(t)
  const { snapshot, location } = snapshotPage()
  assert.equal(location, 'Paramètres (/settings)')
  const expect = (pattern: RegExp) => assert.ok(lineOf(snapshot, pattern), `${pattern} absent de :\n${snapshot}`)

  expect(/^tab "Général" \[ref=e\d+\] \[selected\]$/)
  expect(/^tab "Avancé" \[ref=e\d+\]$/)
  expect(/^alert "Attention Clé manquante"$/)
  expect(/^textbox "Nom" \[ref=e\d+\] value="Base RH" error="Nom trop court"$/)
  expect(/^switch "Historique" \[ref=e\d+\] on$/)
  expect(/^combobox "Modèle" \[ref=e\d+\] value="Mistral Large"$/)
  expect(/^combobox "Langue" \[ref=e\d+\] empty \(placeholder "Choisir une langue"\)$/)
  expect(/^checkbox "Accepter les conditions" \[ref=e\d+\] checked$/)
  expect(/^radio "Document" \[ref=e\d+\] unchecked$/)
  expect(/^radio "FAQ" \[ref=e\d+\] checked$/)
  expect(/^radio "Local" \[ref=e\d+\] checked$/)
  expect(/^radio "Distant" \[ref=e\d+\] unchecked$/)
  expect(/^spinbutton "Taille des segments" \[ref=e\d+\] value="512"$/)
  expect(/^combobox "Liste blanche SSRF" \[ref=e\d+\] values="a\.example\.com, b\.example\.com"$/)
  expect(/^combobox "Étiquettes" \[ref=e\d+\] values="Alpha, Beta"$/)
  expect(/^messages on screen:$/)
  expect(/^alert "Enregistré — Les paramètres sont à jour"$/)

  // The FieldError is read in its field's line, not again as an alert; a leaving toast is not read.
  assert.ok(!lineOf(snapshot, /^alert "Nom trop court"$/), snapshot)
  assert.ok(!snapshot.includes('Ancien message'), snapshot)
  // The tags and badges are read in their field's line only.
  assert.ok(!lineOf(snapshot, /^a\.example\.com$/), snapshot)
  assert.ok(!lineOf(snapshot, /^Alpha$/), snapshot)
  // A <label for> after its checkbox or radio is not read again as text.
  assert.ok(!lineOf(snapshot, /^Accepter les conditions$/), snapshot)
  assert.ok(!lineOf(snapshot, /^Distant$/), snapshot)
})

test('pageSnapshot marque désactivés les contrôles reka désactivés et ne leur donne pas de ref', async t => {
  const html = await render(() => [
    h('div', { class: 'form-item' }, [
      h('label', { class: 'form-label' }, 'Modèle'),
      h(SelectRoot, { disabled: true }, () => h(SelectTrigger, { 'data-slot': 'select-trigger' },
        () => h(SelectValue, { 'data-slot': 'select-value', placeholder: 'Choisir' }))),
    ]),
    h('div', { class: 'setting-row' }, [
      h('div', { class: 'setting-info' }, [h('label', 'Actif')]),
      h('div', { class: 'setting-control' }, [h(SwitchRoot, { 'data-slot': 'switch', disabled: true })]),
    ]),
  ])
  t.after(installDom(`<main>${html}</main>`).restore)
  const { snapshot } = snapshotPage()
  assert.ok(lineOf(snapshot, /^combobox "Modèle" empty \(placeholder "Choisir"\) \[disabled\]$/), snapshot)
  assert.ok(lineOf(snapshot, /^switch "Actif" off \[disabled\]$/), snapshot)
})

test('pageSnapshot lit le Sheet ouvert par-dessus la page, titré par son SheetTitle', async t => {
  const dom = installDom(`
    <main class="platform-route-outlet"><h1>Bases de connaissances</h1><input aria-label="Recherche"></main>
    <div role="dialog" data-slot="sheet-content" data-state="open" aria-labelledby="sheet-title" style="z-index: 3000">
      <div class="setting-drawer__chrome-header">
        <h2 id="sheet-title" data-slot="sheet-title" class="sr-only">Nouveau modèle</h2>
        <div class="setting-drawer__title">Nouveau modèle</div>
      </div>
      <div class="setting-drawer__chrome-body"><div class="setting-drawer__body">
        <div class="form-item"><label class="form-label">Nom</label><input value="gpt"></div>
      </div></div>
    </div>`, { pathname: '/kb' })
  t.after(dom.restore)
  const { snapshot, location } = snapshotPage()
  assert.equal(location, 'Nouveau modèle, over Bases de connaissances (/kb)')
  assert.equal(currentLocation(), location)
  assert.equal(currentView(), 'Nouveau modèle')
  const lines = snapshot.split('\n')
  assert.equal(lines[0], 'dialog "Nouveau modèle"')
  assert.ok(lineOf(snapshot, /^textbox "Nom" \[ref=e\d+\] value="gpt"$/), snapshot)
  // The page under the sheet is not read, nor the sr-only SheetTitle a second time.
  assert.ok(!snapshot.includes('Recherche'), snapshot)
  assert.equal(lines.filter(line => line.trim() === '"Nouveau modèle"' || line.trim() === 'heading [2] "Nouveau modèle"').length, 0, snapshot)
})
