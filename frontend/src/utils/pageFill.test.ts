/**
 * L'Assistant remplit les contrôles shadcn-vue / reka-ui. Les contrôles de test réagissent aux mêmes événements
 * que les primitives reka-ui 2.11 (node_modules/reka-ui/dist) :
 * - SelectTrigger s'ouvre sur keydown Entrée/Espace/flèches ou sur pointerdown du bouton principal ; ouvert au
 *   pointeur, le contenu retient le pointerup suivant (capture, preventDefault) ; SelectItem choisit sur pointerup ;
 *   Échap ferme.
 * - ComboboxTrigger bascule au clic ; ComboboxItem (ListboxItem) choisit au clic, bascule en mode multiple.
 * - Switch, Checkbox, RadioGroupItem, ToggleGroupItem basculent au clic.
 * - NumberFieldInput applique la saisie sur Entrée (ou blur) ; son écouteur change remet la valeur appliquée.
 * - TagsInputInput ajoute la saisie sur Entrée ; TagsInputItemDelete retire l'étiquette au clic.
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { appendHtml, installDom, type MiniDocument, type MiniElement, type MiniInput } from '../test-utils/miniDom.ts'
import { snapshotPage } from './pageSnapshot.ts'
import { fillPage, undoFill } from './pageFill.ts'
import { PageFillError } from './pageText.ts'

const nextTick = (fn: () => void) => queueMicrotask(fn)

function refOf(snapshot: string, pattern: RegExp): string {
  const line = snapshot.split('\n').find(l => pattern.test(l.trim()))
  const ref = line && /\[ref=(e\d+)\]/.exec(line)?.[1]
  assert.ok(ref, `${pattern} absent de :\n${snapshot}`)
  return ref
}

const lineFor = (pattern: RegExp) => snapshotPage().snapshot.split('\n').map(l => l.trim()).find(l => pattern.test(l))

/** A shadcn Select (reka SelectRoot/SelectTrigger/SelectContent) with its options. */
function shadcnSelect(doc: MiniDocument, trigger: MiniElement, labels: string[], options: { keyboard?: boolean } = {}) {
  const valueEl = trigger.querySelector('[data-slot="select-value"]')!
  const placeholder = valueEl.getAttribute('data-placeholder') || ''
  let chosen = ''
  let wrapper: MiniElement | null = null
  const events: string[] = []
  const close = () => {
    wrapper?.remove()
    wrapper = null
    trigger.setAttribute('aria-expanded', 'false')
    trigger.setAttribute('data-state', 'closed')
    trigger.removeAttribute('aria-controls')
  }
  const onEscape = (event: any) => { if (event.key === 'Escape' && wrapper) close() }
  doc.addEventListener('keydown', onEscape)
  const open = (byPointer: boolean) => {
    if (wrapper) return
    trigger.setAttribute('aria-expanded', 'true')
    trigger.setAttribute('data-state', 'open')
    trigger.setAttribute('aria-controls', 'reka-select-content-v-1')
    wrapper = appendHtml(doc.body, `<div data-reka-popper-content-wrapper style="position: fixed">
      <div role="listbox" id="reka-select-content-v-1" data-slot="select-content" data-state="open"><div data-reka-select-viewport>
      ${labels.map((label, i) => `<div role="option" data-slot="select-item" data-value="${i}"
        aria-selected="${label === chosen}" data-state="${label === chosen ? 'checked' : 'unchecked'}">
        <span class="absolute right-2"></span><span id="reka-select-item-text-${i}">${label}</span></div>`).join('')}
      </div></div></div>`)
    for (const option of wrapper.querySelectorAll('[role="option"]')) {
      option.addEventListener('pointerup', (event: any) => {
        events.push('option:pointerup')
        if (event.defaultPrevented) return
        nextTick(() => {
          chosen = option.textContent.trim()
          valueEl.textContent = chosen
          trigger.removeAttribute('data-placeholder')
          close()
        })
      })
      option.addEventListener('click', () => events.push('option:click'))
    }
    if (byPointer) {
      // SelectContentImpl: a pointerup that hardly moved since the opening pointerdown is held back.
      doc.addEventListener('pointerup', (event: any) => { events.push('guard'); event.preventDefault() }, { capture: true, once: true })
    }
  }
  trigger.addEventListener('keydown', (event: any) => {
    events.push(`trigger:keydown:${event.key}`)
    if (options.keyboard !== false && [' ', 'Enter', 'ArrowUp', 'ArrowDown'].includes(event.key)) open(false)
  })
  trigger.addEventListener('pointerdown', (event: any) => {
    events.push('trigger:pointerdown')
    if (event.button === 0 && !event.ctrlKey) open(true)
  })
  return {
    events,
    get value() { return chosen },
    get open() { return !!wrapper },
    reset() { chosen = ''; valueEl.textContent = placeholder; trigger.setAttribute('data-placeholder', '') },
  }
}

const SELECT_HTML = `
  <div class="form-item"><label class="form-label">Modèle</label>
    <button data-slot="select-trigger" id="model" role="combobox" type="button" aria-label="Choisir un modèle"
      aria-expanded="false" aria-autocomplete="none" dir="ltr" data-state="closed" data-placeholder>
      <span data-slot="select-value" data-placeholder="Choisir un modèle" style="pointer-events:none;">Choisir un modèle</span>
    </button>
  </div>`

test('pageFill ouvre un Select shadcn au clavier et choisit l\'option sur pointerup', async t => {
  const dom = installDom(`<main>${SELECT_HTML}</main>`)
  t.after(dom.restore)
  const trigger = dom.document.querySelector('#model')!
  const select = shadcnSelect(dom.document, trigger, ['Mistral Small', 'Mistral Large', 'Llama 3'])
  const ref = refOf(snapshotPage().snapshot, /^combobox "Modèle"/)

  const applied = await fillPage([{ ref, value: 'mistral large' }], 'select-1')
  assert.deepEqual(applied, [{ ref, label: 'Modèle', summary: 'set to "Mistral Large"' }])
  assert.equal(select.value, 'Mistral Large')
  assert.equal(select.open, false)
  assert.deepEqual(select.events.slice(0, 2), ['trigger:keydown:Enter', 'option:pointerup'])
  assert.ok(!select.events.includes('trigger:pointerdown'), select.events.join(', '))
  assert.equal(lineFor(/^combobox "Modèle"/), `combobox "Modèle" [ref=${ref}] value="Mistral Large"`)

  // Undo puts the previous choice back only when there was one to choose; here it was empty.
  const undone = await undoFill('select-1')
  assert.equal(undone.restored + undone.skipped, 1)
})

test('pageFill refuse une option absente, liste les options et referme la liste', async t => {
  const dom = installDom(`<main>${SELECT_HTML}</main>`)
  t.after(dom.restore)
  const select = shadcnSelect(dom.document, dom.document.querySelector('#model')!, ['Mistral Small', 'Llama 3'])
  const ref = refOf(snapshotPage().snapshot, /^combobox "Modèle"/)
  await assert.rejects(fillPage([{ ref, value: 'GPT-5' }], ''), (err: Error) => {
    assert.ok(err instanceof PageFillError)
    assert.equal(err.message, '"GPT-5" is not an option of "Modèle"; options: Mistral Small, Llama 3')
    return true
  })
  assert.equal(select.open, false)
  assert.equal(select.value, '')
})

test('pageFill ouvre au pointeur un Select qui ignore le clavier, sans se faire retenir le pointerup', async t => {
  const dom = installDom(`<main>${SELECT_HTML}</main>`)
  t.after(dom.restore)
  const select = shadcnSelect(dom.document, dom.document.querySelector('#model')!, ['A', 'B'], { keyboard: false })
  const ref = refOf(snapshotPage().snapshot, /^combobox "Modèle"/)
  await fillPage([{ ref, value: 'B' }], '')
  assert.equal(select.value, 'B')
  // The held-back pointerup is the one ending the press on the trigger, not the option's.
  assert.deepEqual(select.events.filter(e => e !== 'option:click'),
    ['trigger:keydown:Enter', 'trigger:pointerdown', 'guard', 'option:pointerup'])
})

/** A reka Combobox (GsSearchSelect / GsMultiSelect): the trigger toggles on click, items choose on click. */
function combobox(doc: MiniDocument, trigger: MiniElement, labels: string[], initial: string[], multiple: boolean) {
  const chosen = new Set(initial)
  let content: MiniElement | null = null
  const render = () => {
    if (multiple) {
      trigger.querySelectorAll('[data-slot="badge"]').forEach(badge => badge.remove())
      for (const label of labels.filter(l => chosen.has(l))) {
        appendHtml(trigger, `<span data-slot="badge"><span class="truncate">${label}</span><button type="button" aria-label="Effacer"></button></span>`)
      }
    } else {
      // GsSearchSelect mutes the span while it shows the placeholder.
      const span = trigger.querySelector('.truncate')!
      span.textContent = [...chosen][0] || ''
      if (chosen.size) span.classList.remove('text-muted-foreground')
      else span.classList.add('text-muted-foreground')
    }
    content?.querySelectorAll('[role="option"]').forEach(option => {
      const on = chosen.has(option.getAttribute('data-label')!)
      option.setAttribute('aria-selected', String(on))
      option.setAttribute('data-state', on ? 'checked' : 'unchecked')
    })
  }
  const setOpen = (open: boolean) => {
    trigger.setAttribute('aria-expanded', String(open))
    if (!open) {
      content?.remove()
      content = null
      return
    }
    trigger.setAttribute('aria-controls', 'reka-combobox-content-v-2')
    content = appendHtml(doc.body, `<div data-reka-popper-content-wrapper><div data-slot="combobox-list" id="reka-combobox-content-v-2" data-state="open">
      <div data-slot="command-input-wrapper"><input role="combobox" placeholder="Rechercher"></div>
      <div role="listbox">${labels.map(label => `<div role="option" data-slot="combobox-item" data-label="${label}">
        <div class="model-option"><span class="model-name">${label}</span><span class="model-size">4.1 GB</span></div></div>`).join('')}</div>
      </div></div>`)
    for (const option of content.querySelectorAll('[role="option"]')) {
      option.addEventListener('click', () => {
        const label = option.getAttribute('data-label')!
        if (multiple) {
          if (chosen.has(label)) chosen.delete(label)
          else chosen.add(label)
        } else {
          chosen.clear()
          chosen.add(label)
          setOpen(false)
        }
        render()
      })
    }
    render()
  }
  trigger.addEventListener('click', () => setOpen(trigger.getAttribute('aria-expanded') !== 'true'))
  doc.addEventListener('keydown', (event: any) => { if (event.key === 'Escape' && content) setOpen(false) })
  render()
  return { chosen, get open() { return !!content } }
}

test('pageFill coche et décoche les options d\'un GsMultiSelect puis referme la liste', async t => {
  const dom = installDom(`<main><div class="form-item"><label class="form-label">Étiquettes</label>
    <div role="combobox" id="tags" tabindex="0" aria-label="Choisir" aria-disabled="false" aria-haspopup="listbox" aria-expanded="false"></div>
  </div></main>`)
  t.after(dom.restore)
  const box = combobox(dom.document, dom.document.querySelector('#tags')!, ['Alpha', 'Beta', 'Gamma'], ['Alpha', 'Beta'], true)
  const ref = refOf(snapshotPage().snapshot, /^combobox "Étiquettes" .*values="Alpha, Beta"$/)
  const applied = await fillPage([{ ref, value: ['Gamma', 'Alpha'] }], 'multi')
  assert.deepEqual([...box.chosen].sort(), ['Alpha', 'Gamma'])
  assert.equal(box.open, false)
  assert.equal(applied[0].summary, 'chose Alpha, Gamma')
  assert.equal((await undoFill('multi')).restored, 1)
  assert.deepEqual([...box.chosen].sort(), ['Alpha', 'Beta'])
})

test('pageFill choisit dans un combobox à une valeur par le nom affiché dans l\'option', async t => {
  const dom = installDom(`<main><div class="form-item"><label class="form-label required">Nom du modèle</label>
    <button role="combobox" id="ollama" type="button" aria-label="Nom du modèle" aria-expanded="false">
      <span class="truncate text-muted-foreground"></span></button></div></main>`)
  t.after(dom.restore)
  const box = combobox(dom.document, dom.document.querySelector('#ollama')!, ['llama3:8b', 'qwen2.5:7b'], [], false)
  const ref = refOf(snapshotPage().snapshot, /^combobox "Nom du modèle"/)
  await fillPage([{ ref, value: 'qwen2.5:7b' }], '')
  assert.deepEqual([...box.chosen], ['qwen2.5:7b'])
  assert.equal(box.open, false)
})

test('pageFill écrit un champ texte par le setter natif et les événements input et change, et l\'annule', async t => {
  const dom = installDom(`<main><div role="group" data-slot="field">
    <label data-slot="field-label" for="kb-name">Nom</label><input data-slot="input" id="kb-name" value="Base RH"></div></main>`)
  t.after(dom.restore)
  const input = dom.document.querySelector('#kb-name') as MiniInput
  const seen: string[] = []
  input.addEventListener('input', () => seen.push(`input:${input.value}`))
  input.addEventListener('change', () => seen.push(`change:${input.value}`))
  const ref = refOf(snapshotPage().snapshot, /^textbox "Nom"/)
  const applied = await fillPage([{ ref, value: 'Base juridique' }], 'text')
  assert.equal(input.value, 'Base juridique')
  assert.deepEqual(seen, ['input:Base juridique', 'change:Base juridique'])
  assert.equal(applied[0].label, 'Nom')
  assert.deepEqual(await undoFill('text'), { restored: 1, skipped: 0 })
  assert.equal(input.value, 'Base RH')
})

test('pageFill bascule Switch, Checkbox et ToggleGroup reka par un clic', async t => {
  const dom = installDom(`<main>
    <div class="setting-row"><div class="setting-info"><label>Historique</label></div>
      <div class="setting-control"><button role="switch" id="sw" type="button" aria-checked="true" data-state="checked" data-slot="switch"></button></div></div>
    <div><button role="checkbox" id="cb" type="button" aria-checked="false" data-state="unchecked" data-slot="checkbox"></button>
      <label for="cb">Accepter</label></div>
    <div class="form-item"><label class="form-label">Type</label>
      <div role="group" data-slot="toggle-group" dir="ltr">
        <button type="button" aria-pressed="true" data-state="on" data-slot="toggle-group-item" value="document">Document</button>
        <button type="button" aria-pressed="false" data-state="off" data-slot="toggle-group-item" value="faq">FAQ</button>
      </div></div>
  </main>`)
  t.after(dom.restore)
  const doc = dom.document
  for (const id of ['sw', 'cb']) {
    const el = doc.querySelector(`#${id}`)!
    el.addEventListener('click', () => {
      const on = el.getAttribute('aria-checked') !== 'true'
      el.setAttribute('aria-checked', String(on))
      el.setAttribute('data-state', on ? 'checked' : 'unchecked')
    })
  }
  const items = doc.querySelectorAll('[data-slot="toggle-group-item"]')
  for (const item of items) {
    item.addEventListener('click', () => items.forEach(other => {
      other.setAttribute('aria-pressed', String(other === item))
      other.setAttribute('data-state', other === item ? 'on' : 'off')
    }))
  }
  const { snapshot } = snapshotPage()
  const applied = await fillPage([
    { ref: refOf(snapshot, /^switch "Historique"/), value: false },
    { ref: refOf(snapshot, /^checkbox "Accepter"/), value: 'checked' },
    { ref: refOf(snapshot, /^radio "FAQ"/), value: true },
  ], 'toggles')
  assert.deepEqual(applied.map(a => a.summary), ['turned off', 'checked', 'checked'])
  assert.equal(doc.querySelector('#sw')!.getAttribute('aria-checked'), 'false')
  assert.equal(doc.querySelector('#cb')!.getAttribute('data-state'), 'checked')
  assert.equal(items[1].getAttribute('data-state'), 'on')
  assert.equal(items[0].getAttribute('data-state'), 'off')
  // Undo of the radio checks the one it replaced.
  assert.deepEqual(await undoFill('toggles'), { restored: 3, skipped: 0 })
  assert.equal(items[0].getAttribute('data-state'), 'on')
  assert.equal(doc.querySelector('#sw')!.getAttribute('aria-checked'), 'true')
})

test('pageFill applique un NumberField reka par Entrée avant change', async t => {
  const dom = installDom(`<main><div class="form-item"><label class="form-label">Taille des segments</label>
    <div role="group"><input id="n" value="512" role="spinbutton" type="text" aria-roledescription="Number field" aria-valuenow="512" data-slot="input"></div></div></main>`)
  t.after(dom.restore)
  const input = dom.document.querySelector('#n') as MiniInput
  let applied = '512'
  input.addEventListener('keydown', (event: any) => {
    if (event.key === 'Enter') {
      applied = input.value
      input.setAttribute('aria-valuenow', applied)
    }
  })
  // handleChange: the shown text goes back to the applied value.
  input.addEventListener('change', () => queueMicrotask(() => { input.value = applied }))
  const ref = refOf(snapshotPage().snapshot, /^spinbutton "Taille des segments"/)
  await fillPage([{ ref, value: 1024 }], '')
  assert.equal(applied, '1024')
  assert.equal(input.value, '1024')
})

test('pageFill remplace les étiquettes d\'un TagsInput reka', async t => {
  const dom = installDom(`<main><div class="setting-control"><div dir="ltr" id="root">
    <div aria-labelledby="t1" aria-current="false" data-state="inactive"><span id="t1">a.example.com</span><button type="button" tabindex="-1" aria-labelledby="t1"></button></div>
    <div aria-labelledby="t2" aria-current="false" data-state="inactive"><span id="t2">b.example.com</span><button type="button" tabindex="-1" aria-labelledby="t2"></button></div>
    <input type="text" autocomplete="off" autocorrect="off" autocapitalize="off" placeholder="Ajouter" aria-label="Liste blanche SSRF">
  </div></div></main>`)
  t.after(dom.restore)
  const doc = dom.document
  const root = doc.querySelector('#root')!
  const input = root.querySelector('input') as MiniInput
  let n = 2
  const wire = (item: MiniElement) => item.querySelector('button')!.addEventListener('click', () => item.remove())
  root.querySelectorAll('[aria-current]').forEach(wire)
  input.addEventListener('keydown', (event: any) => {
    if (event.key !== 'Enter') return
    nextTick(() => {
      if (!input.value) return
      n++
      const item = appendHtml(root, `<div aria-labelledby="t${n}" aria-current="false" data-state="inactive"><span id="t${n}">${input.value}</span><button type="button"></button></div>`)
      root.removeChild(item)
      root.childNodes.splice(root.childNodes.indexOf(input), 0, item)
      item.parentNode = root
      wire(item)
      input.value = ''
    })
  })
  const ref = refOf(snapshotPage().snapshot, /^combobox "Liste blanche SSRF" .*values="a\.example\.com, b\.example\.com"$/)
  const applied = await fillPage([{ ref, value: ['b.example.com', 'c.example.com'] }], '')
  assert.equal(applied[0].summary, 'chose b.example.com, c.example.com')
  assert.deepEqual(root.querySelectorAll('[aria-current] span').map(s => s.textContent), ['b.example.com', 'c.example.com'])
})
