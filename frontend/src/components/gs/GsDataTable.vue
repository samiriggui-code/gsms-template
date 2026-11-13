<script setup lang="ts" generic="T extends Record<string, any>">
/**
 * Tableau de données, à la place du t-table de TDesign, avec la même API de base :
 * `data`, `columns` ({ colKey, title, width, minWidth, align, ellipsis, cell }), `row-key`, `loading`, `empty`,
 * `hover`, `stripe`, `size`, une case par colonne (`<template #colKey="{ row, rowIndex }">`) et `@row-click`.
 * Construit avec le Table de shadcn-vue ; défile horizontalement sur téléphone.
 */
import { computed, h, useSlots, type HTMLAttributes, type VNode } from 'vue'
import { useI18n } from 'vue-i18n'
import { Spinner } from '@/components/ui/spinner'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { cn } from '@/lib/utils'

export interface GsColumn {
  colKey: string
  title?: string
  width?: number | string
  minWidth?: number | string
  align?: 'left' | 'center' | 'right'
  ellipsis?: boolean | unknown
  /** Rendu personnalisé façon TDesign : (h, { row, rowIndex }) => VNode. */
  cell?: (hh: typeof h, ctx: { row: any; rowIndex: number }) => VNode | string | number | null | undefined
  className?: string
}

const props = withDefaults(defineProps<{
  data?: T[] | null
  columns: GsColumn[]
  rowKey?: string
  loading?: boolean
  empty?: string
  hover?: boolean
  stripe?: boolean
  size?: 'small' | 'medium' | 'large'
  class?: HTMLAttributes['class']
}>(), { data: () => [], rowKey: 'id', loading: false, hover: false, stripe: false, size: 'medium' })

const emit = defineEmits<{ 'row-click': [ctx: { row: T; index: number; e: MouseEvent }] }>()
const slots = useSlots()
const { t } = useI18n()

const rows = computed(() => props.data ?? [])
const px = (v?: number | string) => (v === undefined || v === null || v === '' ? undefined
  : typeof v === 'number' || /^\d+$/.test(String(v)) ? `${v}px` : String(v))
const alignClass = (c: GsColumn) => (c.align === 'right' ? 'text-right' : c.align === 'center' ? 'text-center' : '')
const cellPad = computed(() => (props.size === 'small' ? 'py-1.5' : props.size === 'large' ? 'py-3' : 'py-2'))
const keyOf = (row: T, i: number) => String(row?.[props.rowKey] ?? i)
const CellRender = (p: { col: GsColumn; row: T; rowIndex: number }) => p.col.cell?.(h, { row: p.row, rowIndex: p.rowIndex }) ?? null
</script>

<template>
  <div :class="cn('gs-ui relative w-full', props.class)">
    <Table>
      <TableHeader>
        <TableRow class="hover:bg-transparent">
          <TableHead v-for="col in columns" :key="col.colKey" :class="alignClass(col)"
            :style="{ width: px(col.width), minWidth: px(col.minWidth) }">{{ col.title }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="(row, rowIndex) in rows" :key="keyOf(row, rowIndex)"
          :class="[!hover && 'hover:bg-transparent', stripe && rowIndex % 2 === 1 && 'bg-muted/40']"
          @click="(e: MouseEvent) => emit('row-click', { row, index: rowIndex, e })">
          <TableCell v-for="col in columns" :key="col.colKey"
            :class="[alignClass(col), cellPad, col.ellipsis ? 'max-w-0 truncate' : 'whitespace-normal', col.className]"
            :style="{ width: px(col.width), minWidth: px(col.minWidth) }">
            <slot v-if="slots[col.colKey]" :name="col.colKey" :row="row" :row-index="rowIndex" :col="col" />
            <CellRender v-else-if="col.cell" :col="col" :row="row" :row-index="rowIndex" />
            <template v-else>{{ row?.[col.colKey] ?? '' }}</template>
          </TableCell>
        </TableRow>
        <TableEmpty v-if="!loading && !rows.length" :colspan="columns.length">
          <slot name="empty">{{ empty || t('common.noData') }}</slot>
        </TableEmpty>
      </TableBody>
    </Table>
    <div v-if="loading" class="absolute inset-0 grid place-items-center bg-background/60"><Spinner /></div>
  </div>
</template>
