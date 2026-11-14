/**
 * Petit DOM pour les tests qui lisent et remplissent une page (pageSnapshot, pageFill) sous `tsx --test`, sans
 * happy-dom ni jsdom (absents des dépendances). Il couvre ce que ces utilitaires emploient : analyse HTML,
 * sélecteurs CSS simples (balise, #id, .classe, [attr], [attr="v"], [attr^=|$=|*="v"], descendant, enfant `>`,
 * listes à virgules), propagation des événements (capture puis remontée), éléments de formulaire (value,
 * checked, labels, options), tableaux, styles en ligne pour getComputedStyle et getClientRects.
 * Les pseudo-classes ne sont pas prises en charge : un sélecteur qui en contient lève une erreur.
 *
 * `installDom(html)` installe document, window et les classes HTML*Element sur globalThis et rend la fonction
 * qui remet l'environnement d'origine.
 */

/* eslint-disable @typescript-eslint/no-explicit-any */

const VOID = new Set(['area', 'base', 'br', 'col', 'embed', 'hr', 'img', 'input', 'link', 'meta', 'source', 'track', 'wbr'])
const RAW_TEXT = new Set(['script', 'style'])

type Listener = { fn: any; capture: boolean; once: boolean }

let currentDocument: MiniDocument | null = null

export class MiniNode {
  static ELEMENT_NODE = 1
  static TEXT_NODE = 3
  static COMMENT_NODE = 8
  static DOCUMENT_NODE = 9
  nodeType = 0
  parentNode: MiniNode | null = null
  childNodes: MiniNode[] = []
  private listeners = new Map<string, Listener[]>()

  get parentElement(): MiniElement | null {
    return this.parentNode instanceof MiniElement ? this.parentNode : null
  }

  get ownerDocument(): MiniDocument | null {
    let node: MiniNode | null = this
    while (node && !(node instanceof MiniDocument)) node = node.parentNode
    return node as MiniDocument | null
  }

  get isConnected(): boolean {
    return this.ownerDocument !== null
  }

  get textContent(): string {
    return this.childNodes.map(child => child.textContent).join('')
  }

  set textContent(value: string) {
    this.childNodes.forEach(child => { child.parentNode = null })
    this.childNodes = []
    if (value) this.appendChild(new MiniText(value))
  }

  appendChild<T extends MiniNode>(child: T): T {
    child.parentNode?.removeChild(child)
    child.parentNode = this
    this.childNodes.push(child)
    return child
  }

  append(...children: MiniNode[]) {
    children.forEach(child => this.appendChild(child))
  }

  removeChild<T extends MiniNode>(child: T): T {
    this.childNodes = this.childNodes.filter(node => node !== child)
    child.parentNode = null
    return child
  }

  remove() {
    this.parentNode?.removeChild(this)
  }

  contains(node: MiniNode | null): boolean {
    for (let current = node; current; current = current.parentNode) if (current === this) return true
    return false
  }

  addEventListener(type: string, fn: any, options?: boolean | { capture?: boolean; once?: boolean }) {
    if (!fn) return
    const capture = typeof options === 'boolean' ? options : !!options?.capture
    const once = typeof options === 'object' && !!options?.once
    const list = this.listeners.get(type) || []
    if (!list.some(l => l.fn === fn && l.capture === capture)) list.push({ fn, capture, once })
    this.listeners.set(type, list)
  }

  removeEventListener(type: string, fn: any, options?: boolean | { capture?: boolean }) {
    const capture = typeof options === 'boolean' ? options : !!options?.capture
    const list = this.listeners.get(type)
    if (list) this.listeners.set(type, list.filter(l => !(l.fn === fn && l.capture === capture)))
  }

  private invoke(event: any, phase: 'capture' | 'target' | 'bubble', state: { stopped: boolean; immediate: boolean }) {
    const list = [...(this.listeners.get(event.type) || [])]
    Object.defineProperty(event, 'currentTarget', { value: this, configurable: true })
    for (const listener of list) {
      if (state.immediate) return
      if (phase === 'capture' && !listener.capture) continue
      if (phase === 'bubble' && listener.capture) continue
      if (listener.once) this.removeEventListener(event.type, listener.fn, listener.capture)
      if (typeof listener.fn === 'function') listener.fn.call(this, event)
      else listener.fn.handleEvent(event)
    }
  }

  dispatchEvent(event: Event): boolean {
    const path: MiniNode[] = []
    for (let node: MiniNode | null = this; node; node = node.parentNode) path.push(node)
    const state = { stopped: false, immediate: false }
    const e = event as any
    Object.defineProperty(e, 'target', { value: this, configurable: true })
    const stop = e.stopPropagation.bind(e)
    const stopImmediate = e.stopImmediatePropagation.bind(e)
    e.stopPropagation = () => { state.stopped = true; stop() }
    e.stopImmediatePropagation = () => { state.stopped = true; state.immediate = true; stopImmediate() }
    for (let i = path.length - 1; i > 0 && !state.stopped; i--) path[i].invoke(e, 'capture', state)
    if (!state.stopped) path[0].invoke(e, 'target', state)
    if (e.bubbles) {
      for (let i = 1; i < path.length && !state.stopped; i++) path[i].invoke(e, 'bubble', state)
    }
    return !e.defaultPrevented
  }
}

export class MiniText extends MiniNode {
  nodeType = 3
  data: string
  constructor(data: string) {
    super()
    this.data = data
  }

  get textContent(): string {
    return this.data
  }

  set textContent(value: string) {
    this.data = value
  }
}

class MiniComment extends MiniNode {
  nodeType = 8
  get textContent(): string {
    return ''
  }
}

function parseStyle(style: string | null): Record<string, string> {
  const out: Record<string, string> = {}
  for (const part of (style || '').split(';')) {
    const at = part.indexOf(':')
    if (at > 0) out[part.slice(0, at).trim().toLowerCase()] = part.slice(at + 1).trim()
  }
  return out
}

export class MiniElement extends MiniNode {
  nodeType = 1
  tagName: string
  private attrs = new Map<string, string>()

  constructor(tag: string) {
    super()
    this.tagName = tag.toUpperCase()
  }

  get localName() {
    return this.tagName.toLowerCase()
  }

  getAttribute(name: string): string | null {
    return this.attrs.has(name.toLowerCase()) ? this.attrs.get(name.toLowerCase())! : null
  }

  setAttribute(name: string, value: string) {
    this.attrs.set(name.toLowerCase(), String(value))
  }

  hasAttribute(name: string): boolean {
    return this.attrs.has(name.toLowerCase())
  }

  removeAttribute(name: string) {
    this.attrs.delete(name.toLowerCase())
  }

  get id(): string {
    return this.getAttribute('id') || ''
  }

  get className(): string {
    return this.getAttribute('class') || ''
  }

  get classList() {
    const read = () => this.className.split(/\s+/).filter(Boolean)
    const write = (list: string[]) => this.setAttribute('class', list.join(' '))
    return {
      contains: (name: string) => read().includes(name),
      add: (...names: string[]) => write([...new Set([...read(), ...names])]),
      remove: (...names: string[]) => write(read().filter(c => !names.includes(c))),
      toggle: (name: string) => {
        const has = read().includes(name)
        write(has ? read().filter(c => c !== name) : [...read(), name])
        return !has
      },
    }
  }

  get children(): MiniElement[] {
    return this.childNodes.filter((node): node is MiniElement => node instanceof MiniElement)
  }

  get firstElementChild(): MiniElement | null {
    return this.children[0] || null
  }

  private sibling(step: number): MiniElement | null {
    const siblings = this.parentNode ? this.parentNode.childNodes.filter(n => n instanceof MiniElement) : []
    return (siblings[siblings.indexOf(this) + step] as MiniElement) || null
  }

  get previousElementSibling(): MiniElement | null {
    return this.sibling(-1)
  }

  get nextElementSibling(): MiniElement | null {
    return this.sibling(1)
  }

  get style(): Record<string, string> {
    return parseStyle(this.getAttribute('style'))
  }

  /** Hidden by its own markup: display:none inline or the hidden attribute. */
  get selfHidden(): boolean {
    return this.hasAttribute('hidden') || this.style.display === 'none'
  }

  get innerText(): string {
    const parts: string[] = []
    const visit = (node: MiniNode) => {
      if (node instanceof MiniText) parts.push(node.data)
      else if (node instanceof MiniElement && !node.selfHidden && !RAW_TEXT.has(node.localName)) {
        parts.push(' ')
        node.childNodes.forEach(visit)
        parts.push(' ')
      }
    }
    this.childNodes.forEach(visit)
    return parts.join('').replace(/\s+/g, ' ').trim()
  }

  getClientRects(): Array<{ width: number; height: number }> {
    if (!this.isConnected) return []
    for (let el: MiniElement | null = this; el; el = el.parentElement) if (el.selfHidden) return []
    return [{ width: 10, height: 10 }]
  }

  get offsetWidth() {
    return this.getClientRects().length ? 10 : 0
  }

  matches(selector: string): boolean {
    return parseSelectorList(selector).some(complex => matchComplex(this, complex))
  }

  closest(selector: string): MiniElement | null {
    const list = parseSelectorList(selector)
    for (let el: MiniElement | null = this; el; el = el.parentElement) {
      if (list.some(complex => matchComplex(el!, complex))) return el
    }
    return null
  }

  querySelectorAll(selector: string): MiniElement[] {
    const list = parseSelectorList(selector)
    return descendants(this).filter(el => list.some(complex => matchComplex(el, complex)))
  }

  querySelector(selector: string): MiniElement | null {
    return this.querySelectorAll(selector)[0] || null
  }

  focus() {
    const doc = this.ownerDocument
    if (doc) doc.activeElement = this
  }

  blur() {
    const doc = this.ownerDocument
    if (doc && doc.activeElement === this) doc.activeElement = doc.body
  }

  click() {
    this.dispatchEvent(new (globalThis as any).MouseEvent('click', { bubbles: true, cancelable: true, button: 0 }))
  }

  scrollIntoView() {}
  hasPointerCapture() {
    return false
  }

  releasePointerCapture() {}
  setPointerCapture() {}
}

/** Elements that can be named by a <label>. */
class MiniLabelable extends MiniElement {
  get labels(): MiniElement[] {
    const doc = this.ownerDocument
    const found = doc && this.id ? doc.querySelectorAll('label').filter(label => label.getAttribute('for') === this.id) : []
    const wrapping = this.closest('label')
    if (wrapping && !wrapping.hasAttribute('for') && !found.includes(wrapping)) found.push(wrapping)
    return found
  }

  get disabled(): boolean {
    return this.hasAttribute('disabled')
  }

  get name(): string {
    return this.getAttribute('name') || ''
  }

  get form(): MiniElement | null {
    return this.closest('form')
  }
}

export class MiniInput extends MiniLabelable {
  private _value: string | null = null
  private _checked: boolean | null = null
  selectionStart = 0
  selectionEnd = 0

  get type(): string {
    return (this.getAttribute('type') || 'text').toLowerCase()
  }

  get value(): string {
    return this._value ?? this.getAttribute('value') ?? ''
  }

  set value(value: string) {
    this._value = String(value)
  }

  get checked(): boolean {
    return this._checked ?? this.hasAttribute('checked')
  }

  set checked(value: boolean) {
    this._checked = !!value
  }

  get readOnly(): boolean {
    return this.hasAttribute('readonly')
  }

  click() {
    if (this.type === 'checkbox') this.checked = !this.checked
    else if (this.type === 'radio') this.checked = true
    super.click()
  }
}

export class MiniTextArea extends MiniLabelable {
  private _value: string | null = null
  selectionStart = 0
  selectionEnd = 0

  get value(): string {
    return this._value ?? this.textContent
  }

  set value(value: string) {
    this._value = String(value)
  }

  get readOnly(): boolean {
    return this.hasAttribute('readonly')
  }

  get type() {
    return 'textarea'
  }
}

export class MiniOption extends MiniElement {
  private _selected: boolean | null = null
  get text(): string {
    return this.textContent.replace(/\s+/g, ' ').trim()
  }

  get value(): string {
    return this.getAttribute('value') ?? this.text
  }

  get selected(): boolean {
    return this._selected ?? this.hasAttribute('selected')
  }

  set selected(value: boolean) {
    this._selected = value
  }
}

export class MiniSelect extends MiniLabelable {
  get multiple(): boolean {
    return this.hasAttribute('multiple')
  }

  get options(): MiniOption[] {
    return this.querySelectorAll('option') as MiniOption[]
  }

  get selectedOptions(): MiniOption[] {
    const chosen = this.options.filter(option => option.selected)
    return chosen.length || this.multiple ? chosen : this.options.slice(0, 1)
  }

  get value(): string {
    return this.selectedOptions[0]?.value ?? ''
  }

  set value(value: string) {
    this.options.forEach(option => { option.selected = option.value === value })
  }
}

export class MiniButton extends MiniLabelable {
  get type(): string {
    return (this.getAttribute('type') || 'submit').toLowerCase()
  }
}

export class MiniAnchor extends MiniElement {}
export class MiniFieldSet extends MiniElement {
  get disabled(): boolean {
    return this.hasAttribute('disabled')
  }
}

export class MiniTable extends MiniElement {
  get rows(): MiniTableRow[] {
    return this.querySelectorAll('tr').filter(row => row.closest('table') === this) as MiniTableRow[]
  }

  get caption(): MiniElement | null {
    return this.children.find(child => child.localName === 'caption') || null
  }
}

export class MiniTableRow extends MiniElement {
  get cells(): MiniElement[] {
    return this.children.filter(child => child.localName === 'td' || child.localName === 'th')
  }
}

const ELEMENT_CLASSES: Record<string, typeof MiniElement> = {
  input: MiniInput, textarea: MiniTextArea, select: MiniSelect, option: MiniOption, button: MiniButton,
  a: MiniAnchor, fieldset: MiniFieldSet, table: MiniTable, tr: MiniTableRow, label: MiniElement,
}

export class MiniDocument extends MiniNode {
  nodeType = 9
  documentElement: MiniElement
  head: MiniElement
  body: MiniElement
  activeElement: MiniElement | null
  title = ''

  constructor() {
    super()
    this.documentElement = this.appendChild(createElement('html'))
    this.head = this.documentElement.appendChild(createElement('head'))
    this.body = this.documentElement.appendChild(createElement('body'))
    this.activeElement = this.body
  }

  createElement(tag: string) {
    return createElement(tag)
  }

  getElementById(id: string): MiniElement | null {
    return descendants(this.documentElement).find(el => el.id === id) || null
  }

  querySelectorAll(selector: string): MiniElement[] {
    const list = parseSelectorList(selector)
    return [this.documentElement, ...descendants(this.documentElement)]
      .filter(el => list.some(complex => matchComplex(el, complex)))
  }

  querySelector(selector: string): MiniElement | null {
    return this.querySelectorAll(selector)[0] || null
  }
}

export function createElement(tag: string): MiniElement {
  const Cls = ELEMENT_CLASSES[tag.toLowerCase()] || MiniElement
  return new Cls(tag)
}

function descendants(root: MiniNode): MiniElement[] {
  const out: MiniElement[] = []
  const visit = (node: MiniNode) => {
    for (const child of node.childNodes) {
      if (child instanceof MiniElement) {
        out.push(child)
        visit(child)
      }
    }
  }
  visit(root)
  return out
}

// ---------- HTML ----------

function decode(text: string): string {
  return text
    .replace(/&nbsp;/g, ' ').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"')
    .replace(/&#39;|&apos;/g, "'").replace(/&#(\d+);/g, (_, n) => String.fromCodePoint(Number(n)))
    .replace(/&amp;/g, '&')
}

/** Parses an HTML fragment into nodes (no implied tags, which the fixtures do not rely on). */
export function parseHtml(html: string): MiniNode[] {
  const root = new MiniElement('template')
  const stack: MiniNode[] = [root]
  const top = () => stack[stack.length - 1]
  const tag = /<!--[\s\S]*?-->|<!doctype[^>]*>|<\/([a-zA-Z][\w-]*)\s*>|<([a-zA-Z][\w-]*)((?:\s+[^\s"'>/=]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'>]+))?)*)\s*(\/?)>/gi
  let last = 0
  for (let match = tag.exec(html); match; match = tag.exec(html)) {
    if (match.index > last) top().appendChild(new MiniText(decode(html.slice(last, match.index))))
    last = tag.lastIndex
    const [whole, closing, opening, attrs, selfClosing] = match
    if (whole.startsWith('<!--')) {
      top().appendChild(new MiniComment())
    } else if (closing) {
      const name = closing.toUpperCase()
      for (let i = stack.length - 1; i > 0; i--) {
        if ((stack[i] as MiniElement).tagName === name) {
          stack.length = i
          break
        }
      }
    } else if (opening) {
      const el = createElement(opening)
      const attr = /([^\s"'>/=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+)))?/g
      for (let a = attr.exec(attrs); a; a = attr.exec(attrs)) el.setAttribute(a[1], decode(a[2] ?? a[3] ?? a[4] ?? ''))
      top().appendChild(el)
      const name = opening.toLowerCase()
      if (RAW_TEXT.has(name)) {
        const end = html.toLowerCase().indexOf(`</${name}`, last)
        const stop = end < 0 ? html.length : end
        el.appendChild(new MiniText(html.slice(last, stop)))
        last = stop
        tag.lastIndex = stop
      } else if (!VOID.has(name) && !selfClosing) {
        stack.push(el)
      }
    }
  }
  if (last < html.length) top().appendChild(new MiniText(decode(html.slice(last))))
  const nodes = [...root.childNodes]
  nodes.forEach(node => root.removeChild(node))
  return nodes
}

/** Parses HTML and appends it to parent; returns the first element added. */
export function appendHtml(parent: MiniNode, html: string): MiniElement {
  const nodes = parseHtml(html)
  nodes.forEach(node => parent.appendChild(node))
  return nodes.find((node): node is MiniElement => node instanceof MiniElement)!
}

// ---------- selectors ----------

type AttrTest = { name: string; op?: string; value?: string }
type Compound = { tag?: string; id?: string; classes: string[]; attrs: AttrTest[] }
type Complex = Array<{ compound: Compound; combinator: ' ' | '>' | null }>

const selectorCache = new Map<string, Complex[]>()

function splitTopLevel(selector: string): string[] {
  const parts: string[] = []
  let depth = 0
  let quote = ''
  let start = 0
  for (let i = 0; i < selector.length; i++) {
    const c = selector[i]
    if (quote) {
      if (c === quote) quote = ''
    } else if (c === '"' || c === "'") quote = c
    else if (c === '[') depth++
    else if (c === ']') depth--
    else if (c === ',' && depth === 0) {
      parts.push(selector.slice(start, i))
      start = i + 1
    }
  }
  parts.push(selector.slice(start))
  return parts.map(p => p.trim()).filter(Boolean)
}

function parseComplex(selector: string): Complex {
  const out: Complex = []
  let i = 0
  let combinator: ' ' | '>' | null = null
  const s = selector.trim()
  while (i < s.length) {
    const compound: Compound = { classes: [], attrs: [] }
    let read = false
    while (i < s.length && !/[\s>]/.test(s[i])) {
      read = true
      const c = s[i]
      if (c === ':') throw new Error(`miniDom: pseudo-classes are not supported (${selector})`)
      if (c === '#' || c === '.') {
        const m = /^[\w-]+/.exec(s.slice(i + 1))
        if (!m) throw new Error(`miniDom: bad selector ${selector}`)
        if (c === '#') compound.id = m[0]
        else compound.classes.push(m[0])
        i += 1 + m[0].length
      } else if (c === '[') {
        const m = /^\[\s*([\w-]+)\s*(?:([\^$*~|]?=)\s*(?:"([^"]*)"|'([^']*)'|([^\]\s]+)))?\s*\]/.exec(s.slice(i))
        if (!m) throw new Error(`miniDom: bad attribute selector ${selector}`)
        compound.attrs.push({ name: m[1].toLowerCase(), op: m[2], value: m[3] ?? m[4] ?? m[5] })
        i += m[0].length
      } else if (c === '*') {
        i++
      } else {
        const m = /^[\w-]+/.exec(s.slice(i))
        if (!m) throw new Error(`miniDom: bad selector ${selector}`)
        compound.tag = m[0].toUpperCase()
        i += m[0].length
      }
    }
    if (read) {
      out.push({ compound, combinator })
      combinator = null
    }
    while (i < s.length && /[\s>]/.test(s[i])) {
      if (s[i] === '>') combinator = '>'
      else if (combinator === null) combinator = ' '
      i++
    }
  }
  return out
}

function parseSelectorList(selector: string): Complex[] {
  let list = selectorCache.get(selector)
  if (!list) {
    list = splitTopLevel(selector).map(parseComplex)
    selectorCache.set(selector, list)
  }
  return list
}

function matchCompound(el: MiniElement, c: Compound): boolean {
  if (c.tag && el.tagName !== c.tag) return false
  if (c.id && el.id !== c.id) return false
  if (c.classes.some(name => !el.classList.contains(name))) return false
  return c.attrs.every(({ name, op, value }) => {
    const actual = el.getAttribute(name)
    if (actual === null) return false
    if (!op) return true
    const v = value ?? ''
    switch (op) {
      case '=': return actual === v
      case '^=': return v !== '' && actual.startsWith(v)
      case '$=': return v !== '' && actual.endsWith(v)
      case '*=': return v !== '' && actual.includes(v)
      case '~=': return actual.split(/\s+/).includes(v)
      case '|=': return actual === v || actual.startsWith(`${v}-`)
      default: return false
    }
  })
}

function matchComplex(el: MiniElement, complex: Complex, index = complex.length - 1): boolean {
  const { compound, combinator } = complex[index]
  if (!matchCompound(el, compound)) return false
  if (index === 0) return true
  if (combinator === '>') {
    const parent = el.parentElement
    return !!parent && matchComplex(parent, complex, index - 1)
  }
  for (let ancestor = el.parentElement; ancestor; ancestor = ancestor.parentElement) {
    if (matchComplex(ancestor, complex, index - 1)) return true
  }
  return false
}

// ---------- events ----------

function defineInit(event: Event, init: Record<string, unknown>, defaults: Record<string, unknown>) {
  for (const key of Object.keys(defaults)) {
    Object.defineProperty(event, key, { value: init[key] ?? defaults[key], configurable: true })
  }
}

const MOUSE_DEFAULTS = { button: 0, buttons: 0, ctrlKey: false, altKey: false, metaKey: false, shiftKey: false, pageX: 0, pageY: 0, clientX: 0, clientY: 0, relatedTarget: null }

class MiniMouseEvent extends Event {
  constructor(type: string, init: Record<string, any> = {}) {
    super(type, init)
    defineInit(this, init, MOUSE_DEFAULTS)
  }
}

class MiniPointerEvent extends MiniMouseEvent {
  constructor(type: string, init: Record<string, any> = {}) {
    super(type, init)
    defineInit(this, init, { pointerId: 1, pointerType: 'mouse', isPrimary: true })
  }
}

class MiniKeyboardEvent extends Event {
  constructor(type: string, init: Record<string, any> = {}) {
    super(type, init)
    defineInit(this, init, { key: '', code: '', ctrlKey: false, altKey: false, metaKey: false, shiftKey: false, isComposing: false, repeat: false })
  }
}

// ---------- install ----------

export interface MiniDomOptions {
  pathname?: string
  title?: string
}

/** Installs a document whose body holds html; returns the function that restores the previous globals. */
export function installDom(html = '', options: MiniDomOptions = {}): { document: MiniDocument; restore: () => void } {
  const doc = new MiniDocument()
  doc.title = options.title ?? ''
  if (html) appendHtml(doc.body, html)
  currentDocument = doc
  const getComputedStyle = (el: MiniElement) => {
    const style = el.style
    return {
      display: style.display || (el.hasAttribute('hidden') ? 'none' : 'block'),
      visibility: style.visibility || 'visible',
      zIndex: style['z-index'] || 'auto',
    }
  }
  const window = { location: { pathname: options.pathname ?? '/', hash: '' }, getComputedStyle, document: doc }
  const globals: Record<string, unknown> = {
    document: doc, window, getComputedStyle,
    Node: MiniNode, Element: MiniElement, HTMLElement: MiniElement,
    HTMLInputElement: MiniInput, HTMLTextAreaElement: MiniTextArea, HTMLSelectElement: MiniSelect,
    HTMLOptionElement: MiniOption, HTMLButtonElement: MiniButton, HTMLAnchorElement: MiniAnchor,
    HTMLTableElement: MiniTable, HTMLFieldSetElement: MiniFieldSet,
    MouseEvent: MiniMouseEvent, PointerEvent: MiniPointerEvent, KeyboardEvent: MiniKeyboardEvent,
  }
  const g = globalThis as any
  const previous = Object.fromEntries(Object.keys(globals).map(key => [key, Object.getOwnPropertyDescriptor(g, key)]))
  for (const [key, value] of Object.entries(globals)) {
    Object.defineProperty(g, key, { value, configurable: true, writable: true })
  }
  return {
    document: doc,
    restore() {
      for (const [key, descriptor] of Object.entries(previous)) {
        if (descriptor) Object.defineProperty(g, key, descriptor)
        else delete g[key]
      }
      if (currentDocument === doc) currentDocument = null
    },
  }
}
