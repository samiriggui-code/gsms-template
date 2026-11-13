/**
 * Faux composants shadcn-vue pour les tests qui rendent un écran dans un DOM simulé (renderer maison).
 * Chaque composant produit l'élément que produisait son équivalent TDesign dans ces tests (« input », « button »,
 * « checkbox », « popup », « popconfirm », « dialog »…), avec les attributs et écouteurs reçus : les tests gardent
 * donc les mêmes vérifications. `resolve(name)` renvoie le module à fournir pour un import, ou undefined.
 */
import type * as Vue from 'vue'

export function shadcnRenderStubs(vue: typeof Vue) {
  const el = (type: string) => vue.defineComponent({
    name: `stub-${type}`,
    setup: (_props, { slots }) => () => vue.h(type, {}, slots.default?.()),
  })
  // Champs : l'émission passe par Vue, qui applique les modificateurs de v-model (.trim, .number) comme en vrai.
  const field = (type: string) => vue.defineComponent({
    name: `stub-${type}`,
    props: { modelValue: { type: null, default: undefined }, modelModifiers: { type: Object, default: undefined } },
    emits: ['update:modelValue'],
    setup: (props, { emit, slots }) => () => vue.h(type, {
      value: props.modelValue,
      onInput: (value: unknown) => emit('update:modelValue', value),
      'onUpdate:modelValue': (value: unknown) => emit('update:modelValue', value),
    }, slots.default?.()),
  })
  const OPEN = Symbol('open')
  // Popover / Dialog / Sheet : « open » contrôlé ; l'élément racine émet update:open via onOpen / onClose.
  const overlay = (type: string) => vue.defineComponent({
    name: `stub-${type}`,
    props: { open: { type: Boolean, default: undefined } },
    emits: ['update:open'],
    setup(props, { slots, emit }) {
      // Ouvert seulement quand on l'ouvre : contrôlé par « open », sinon état interne (fermé au départ).
      const inner = vue.ref(props.open === true)
      vue.watch(() => props.open, (v) => { if (v !== undefined) inner.value = v })
      const set = (v: boolean) => { inner.value = v; emit('update:open', v) }
      vue.provide(OPEN, inner)
      return () => vue.h(type, { open: inner.value, onOpen: () => set(true), onClose: () => set(false) }, slots.default?.())
    },
  })
  const passthrough = (type: string) => vue.defineComponent({
    name: `stub-${type}`,
    setup: (_props, { slots }) => () => vue.h(type, {}, slots.default?.()),
  })
  const whenOpen = (type: string) => vue.defineComponent({
    name: `stub-${type}`,
    setup(_props, { slots }) {
      const open = vue.inject<Vue.Ref<boolean> | null>(OPEN, null)
      return () => (open && !open.value ? null : vue.h(type, {}, slots.default?.()))
    },
  })
  const toast = { success() {}, error() {}, warning() {}, info() {}, message() {} }

  const modules: Record<string, unknown> = {
    '@/components/ui/input': { Input: field('input') },
    '@/components/ui/textarea': { Textarea: field('textarea') },
    '@/components/ui/button': { Button: el('button') },
    '@/components/ui/checkbox': { Checkbox: el('checkbox') },
    '@/components/ui/label': { Label: el('label') },
    '@/components/ui/switch': { Switch: el('switch') },
    '@/components/ui/spinner': { Spinner: el('loading') },
    '@/components/ui/skeleton': { Skeleton: el('skeleton') },
    '@/components/ui/badge': { Badge: el('tag') },
    '@/components/ui/empty': { Empty: el('empty'), EmptyDescription: passthrough('empty-description'),
      EmptyHeader: passthrough('empty-header'), EmptyTitle: passthrough('empty-title'),
      EmptyMedia: passthrough('empty-media'), EmptyContent: passthrough('empty-content') },
    '@/components/ui/popover': { Popover: overlay('popup'), PopoverTrigger: passthrough('popup-trigger'),
      PopoverContent: whenOpen('popup-content'), PopoverAnchor: passthrough('popup-anchor') },
    '@/components/ui/dialog': { Dialog: overlay('dialog'), DialogContent: whenOpen('dialog-content'),
      DialogHeader: passthrough('dialog-header'), DialogFooter: passthrough('dialog-footer'),
      DialogTitle: passthrough('dialog-title'), DialogDescription: passthrough('dialog-description'),
      DialogClose: passthrough('dialog-close'), DialogTrigger: passthrough('dialog-trigger') },
    '@/components/ui/sheet': { Sheet: overlay('drawer'), SheetContent: whenOpen('drawer-content'),
      SheetHeader: passthrough('drawer-header'), SheetFooter: passthrough('drawer-footer'),
      SheetTitle: passthrough('drawer-title'), SheetDescription: passthrough('drawer-description'),
      SheetClose: passthrough('drawer-close'), SheetTrigger: passthrough('drawer-trigger') },
    '@/components/ui/dropdown-menu': { DropdownMenu: overlay('dropdown'), DropdownMenuTrigger: passthrough('dropdown-trigger'),
      DropdownMenuContent: whenOpen('dropdown-content'), DropdownMenuItem: el('dropdown-item'),
      DropdownMenuSeparator: el('dropdown-separator'), DropdownMenuLabel: el('dropdown-label'),
      DropdownMenuGroup: passthrough('dropdown-group') },
    '@/components/ui/select': { Select: el('select'), SelectTrigger: passthrough('select-trigger'),
      SelectValue: el('select-value'), SelectContent: passthrough('select-content'), SelectItem: el('option') },
    '@/components/ui/radio-group': { RadioGroup: el('radio-group'), RadioGroupItem: el('radio') },
    '@/components/ui/toggle-group': { ToggleGroup: el('radio-group'), ToggleGroupItem: el('radio-button') },
    '@/components/ui/table': { Table: el('table'), TableHeader: el('thead'), TableBody: el('tbody'),
      TableRow: el('tr'), TableHead: el('th'), TableCell: el('td'), TableEmpty: el('td-empty') },
    '@/components/ui/alert': { Alert: el('alert'), AlertDescription: passthrough('alert-description'),
      AlertTitle: passthrough('alert-title') },
    '@/components/ui/tabs': { Tabs: el('tabs'), TabsList: passthrough('tabs-list'), TabsTrigger: el('tab'),
      TabsContent: passthrough('tab-content') },
    '@/components/ui/slider': { Slider: el('slider') },
    '@/components/ui/number-field': { NumberField: el('input-number'), NumberFieldContent: passthrough('nf-content'),
      NumberFieldInput: el('nf-input'), NumberFieldIncrement: el('nf-inc'), NumberFieldDecrement: el('nf-dec') },
    '@/components/ui/input-group': { InputGroup: passthrough('input-group'), InputGroupAddon: passthrough('input-addon'),
      InputGroupInput: field('input'), InputGroupButton: el('button'), InputGroupText: passthrough('input-text') },
    '@/components/gs/AppIcon.vue': { default: el('icon') },
    '@/components/gs/GsTooltip.vue': { default: el('tooltip') },
    '@/components/gs/GsConfirm.vue': { default: el('popconfirm') },
    '@/components/gs/GsSearchInput.vue': { default: field('input') },
    '@/components/gs/GsSearchSelect.vue': { default: el('select') },
    '@/components/gs/GsSelect.vue': { default: el('select') },
    '@/components/gs/GsMultiSelect.vue': { default: el('select') },
    '@/components/gs/GsPagination.vue': { default: el('pagination') },
    '@/components/gs/GsRadioMark.vue': { default: el('radio') },
    '@lucide/vue': new Proxy({}, { get: () => el('icon') }),
    'vue-sonner': { toast },
    '@/lib/tagVariant': { tagVariant: () => 'secondary' },
    '@/lib/confirm': { confirmDialog: async () => true },
    '@/lib/utils': { cn: (...c: unknown[]) => c.filter(Boolean).join(' ') },
  }
  // Modules ES : sans __esModule, l'import par défaut serait enveloppé une seconde fois par TypeScript.
  for (const value of Object.values(modules)) {
    if (value && typeof value === 'object') {
      try { Object.defineProperty(value, '__esModule', { value: true }) } catch { /* Proxy */ }
    }
  }
  return { modules, toast, resolve: (name: string) => modules[name] }
}
