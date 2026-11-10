import assert from 'node:assert/strict'
import test from 'node:test'

import type { SessionForGrouping } from './sessionGrouping'
import { createEmptyBucket, type SidebarSessionBucket } from './sessionSidebarBuckets'
import {
  bucketAutoPaginates,
  selectSidebarWebSessions,
  sidebarBucketListFilters,
  visibleSidebarItems,
  webBucketNeedsMoreRecent,
} from './sessionSidebarRecent'

const NOW = Date.parse('2026-11-08T12:00:00Z')
const daysAgo = (n: number) => new Date(NOW - n * 86_400_000).toISOString()
const row = (id: string, days: number, extra: Partial<SessionForGrouping> = {}): SessionForGrouping => ({
  id,
  updated_at: daysAgo(days),
  ...extra,
})
const ids = (rows: SessionForGrouping[]) => rows.map((r) => r.id)

const webBucket = (items: SessionForGrouping[], total = items.length): SidebarSessionBucket => ({
  ...createEmptyBucket({ key: 'web', apiSource: 'web', label: 'Web', kind: 'web' }),
  items,
  total,
  loaded: true,
})

test('barre : les épinglées, puis les 8 dernières', () => {
  const recent = Array.from({ length: 12 }, (_, i) => row(`r${i}`, i))
  const pinned = row('p', 90, { is_pinned: true })
  assert.deepEqual(
    ids(selectSidebarWebSessions([pinned, ...recent], { now: NOW })),
    ['p', 'r0', 'r1', 'r2', 'r3', 'r4', 'r5', 'r6', 'r7'],
  )
})

test('barre : sans activité depuis 30 jours et non épinglée, la conversation sort de la barre', () => {
  const items = [row('fraiche', 29), row('vieille', 31), row('epinglee', 400, { is_pinned: true })]
  assert.deepEqual(ids(selectSidebarWebSessions(items, { now: NOW })), ['epinglee', 'fraiche'])
})

test('barre : la conversation ouverte reste visible hors des 8, sans en déplacer aucune', () => {
  const recent = Array.from({ length: 10 }, (_, i) => row(`r${i}`, i))
  const items = [...recent, row('ancienne', 60)]
  const picked = selectSidebarWebSessions(items, { now: NOW, currentId: 'ancienne' })
  assert.deepEqual(ids(picked), ['r0', 'r1', 'r2', 'r3', 'r4', 'r5', 'r6', 'r7', 'ancienne'])
})

test('barre : une ouverte déjà dans le lot n’est pas doublée, une inconnue n’ajoute rien', () => {
  const items = [row('a', 1), row('b', 2)]
  assert.deepEqual(ids(selectSidebarWebSessions(items, { now: NOW, currentId: 'b' })), ['a', 'b'])
  assert.deepEqual(ids(selectSidebarWebSessions(items, { now: NOW, currentId: 'absente' })), ['a', 'b'])
})

test('barre : une conversation tout juste créée, sans date, passe en tête', () => {
  const items = [row('ancienne', 2), { id: 'nouvelle' }]
  assert.deepEqual(ids(selectSidebarWebSessions(items, { now: NOW })), ['nouvelle', 'ancienne'])
})

test('barre : ne modifie pas les lignes reçues', () => {
  const items = [row('b', 2), row('a', 1)]
  selectSidebarWebSessions(items, { now: NOW })
  assert.deepEqual(ids(items), ['b', 'a'])
})

test('barre : les dossiers de canaux gardent toute leur liste et leur défilement', () => {
  const channel: SidebarSessionBucket = {
    ...createEmptyBucket({ key: 'im:slack', apiSource: 'slack', label: 'Slack', kind: 'im' }),
    items: Array.from({ length: 12 }, (_, i) => row(`c${i}`, 90)),
    loaded: true,
  }
  assert.equal(visibleSidebarItems(channel, { now: NOW }).length, 12)
  assert.equal(bucketAutoPaginates(channel), true)
  assert.equal(sidebarBucketListFilters(channel), undefined)
})

test('barre : le dossier web ne défile plus et ne demande que des conversations avec message', () => {
  const web = webBucket([row('a', 1)], 40)
  assert.equal(bucketAutoPaginates(web), false)
  assert.deepEqual(sidebarBucketListFilters(web), { hasMessages: true })
})

test('chargement : on complète le lot seulement s’il reste des lignes actives à trouver', () => {
  const eight = Array.from({ length: 8 }, (_, i) => row(`r${i}`, i))
  assert.equal(webBucketNeedsMoreRecent(webBucket(eight, 40), NOW), false, 'lot plein')
  assert.equal(webBucketNeedsMoreRecent(webBucket([row('a', 1)], 1), NOW), false, 'tout est chargé')
  assert.equal(webBucketNeedsMoreRecent(webBucket([row('a', 1), row('b', 45)], 40), NOW), false, 'la suite est plus ancienne')
  assert.equal(webBucketNeedsMoreRecent(webBucket([row('a', 1)], 40), NOW), true, 'la suite peut compléter')
  const onlyPinned = Array.from({ length: 30 }, (_, i) => row(`p${i}`, 200, { is_pinned: true }))
  assert.equal(webBucketNeedsMoreRecent(webBucket(onlyPinned, 40), NOW), true, 'les épinglées passent d’abord')
})
