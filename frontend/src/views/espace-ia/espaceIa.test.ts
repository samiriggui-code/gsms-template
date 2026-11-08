import assert from 'node:assert/strict'
import test from 'node:test'
import { scheduleFormFromTrigger, triggerFromScheduleForm } from '../../../utils/automationSchedule.ts'
import {
  AUTOMATION_TEMPLATES,
  templateAvailability,
  templateDraft,
  templateLocale,
} from './automationTemplates.ts'
import { PRODUCTION_EXAMPLES, examplePrompt } from './productionExamples.ts'
import {
  UNKNOWN_READINESS,
  agentCapabilities,
  listPresence,
  toolboxSectionWorks,
} from './workspaceReadiness.ts'
import fr from './i18n/fr-FR.ts'
import en from './i18n/en-US.ts'

test('chaque modèle d\'automatisation est complet, en français et en anglais', () => {
  const ids = AUTOMATION_TEMPLATES.map((tpl) => tpl.id)
  assert.equal(new Set(ids).size, ids.length, 'identifiants uniques')
  assert.deepEqual(ids, ['briefMatin', 'veilleHebdo'])
  for (const tpl of AUTOMATION_TEMPLATES) {
    for (const lang of ['fr', 'en'] as const) {
      assert.ok(tpl.name[lang].trim(), `${tpl.id} nom ${lang}`)
      assert.ok(tpl.description[lang].trim(), `${tpl.id} description ${lang}`)
      assert.ok(tpl.instruction[lang].length > 200, `${tpl.id} consigne ${lang}`)
      assert.ok(tpl.instruction[lang].length <= 20000, `${tpl.id} consigne ${lang} : limite de l'éditeur`)
      assert.ok(tpl.name[lang].length <= 100, `${tpl.id} nom ${lang} : limite de l'éditeur`)
    }
    assert.ok(typeof (fr.automations.templates as Record<string, { tag: string }>)[tpl.id]?.tag === 'string')
    assert.ok(typeof (en.automations.templates as Record<string, { tag: string }>)[tpl.id]?.tag === 'string')
  }
})

test('les modèles sont en lecture seule et ne demandent jamais d\'action', () => {
  for (const tpl of AUTOMATION_TEMPLATES) {
    for (const locale of ['fr-FR', 'en-US']) {
      const draft = templateDraft(tpl, locale)
      assert.equal(draft.access_level, 'read_only', tpl.id)
      assert.equal(draft.session_mode, 'per_run')
      assert.equal(draft.overlap_policy, 'skip')
    }
  }
})

test('les consignes demandent une relecture humaine et de ne rien inventer', () => {
  for (const tpl of AUTOMATION_TEMPLATES) {
    assert.match(tpl.instruction.fr, /à relire par une personne/)
    assert.match(tpl.instruction.fr, /N'invente aucune donnée/)
    assert.match(tpl.instruction.en, /reviewed by a person/)
    assert.match(tpl.instruction.en, /Do not invent any data/)
  }
})

test('l\'horaire de chaque modèle s\'ouvre dans un réglage simple de l\'éditeur', () => {
  for (const tpl of AUTOMATION_TEMPLATES) {
    assert.equal(tpl.timezone, 'Europe/Paris')
    assert.equal(tpl.cron.split(' ').length, 5)
    const trigger = templateDraft(tpl, 'fr').trigger!
    const form = scheduleFormFromTrigger(trigger)
    assert.notEqual(form.kind, 'custom', `${tpl.id} : ${tpl.cron}`)
    assert.deepEqual(triggerFromScheduleForm(form, trigger.timezone!), trigger)
  }
})

test('chaque besoin d\'un modèle a son texte', () => {
  for (const tpl of AUTOMATION_TEMPLATES) {
    for (const need of [...tpl.requires, ...tpl.optional]) {
      assert.equal(typeof fr.needs[need], 'string')
      assert.equal(typeof en.needs[need], 'string')
    }
  }
})

test('disponibilité d\'un modèle : l\'inconnu ne bloque pas, l\'absence connue oui', () => {
  const brief = AUTOMATION_TEMPLATES.find((tpl) => tpl.id === 'briefMatin')!
  const veille = AUTOMATION_TEMPLATES.find((tpl) => tpl.id === 'veilleHebdo')!
  const unknown = { knowledge: null, webSearch: null }
  assert.deepEqual(templateAvailability(brief, unknown), { usable: true, missing: [], limited: [] })
  assert.deepEqual(templateAvailability(brief, { ...unknown, knowledge: false }),
    { usable: false, missing: ['knowledge'], limited: [] })
  assert.deepEqual(templateAvailability(veille, { knowledge: false, webSearch: true }),
    { usable: true, missing: [], limited: ['knowledge'] })
})

test('langue des modèles : anglais pour une interface anglaise, français sinon', () => {
  assert.equal(templateLocale('en-US'), 'en')
  assert.equal(templateLocale('fr-FR'), 'fr')
  assert.equal(templateLocale('zh-CN'), 'fr')
  assert.equal(templateLocale(undefined), 'fr')
  const tpl = AUTOMATION_TEMPLATES[0]
  assert.equal(templateDraft(tpl, 'en-US').name, tpl.name.en)
  assert.equal(templateDraft(tpl, 'fr-FR').instruction, tpl.instruction.fr)
})

test('exemples de productions : à relire par une personne', () => {
  for (const example of PRODUCTION_EXAMPLES) {
    assert.match(examplePrompt(example, 'fr-FR'), /à relire par une personne/)
    assert.match(examplePrompt(example, 'en-US'), /reviewed by a person/)
    assert.equal(typeof fr.productions.examples[example.id].title, 'string')
    assert.equal(typeof en.productions.examples[example.id].desc, 'string')
  }
})

test('état de l\'espace lu dans les réponses de l\'API', () => {
  assert.equal(listPresence({ data: [] }), false)
  assert.equal(listPresence({ data: [{ id: 1 }] }), true)
  assert.equal(listPresence([{ id: 1 }]), true)
  assert.equal(listPresence({ success: true }), null)
  assert.equal(listPresence(null), null)
})

test('Boîte à outils : seuls les onglets qui ne peuvent pas marcher sont cachés', () => {
  for (const section of ['skills', 'mcp', 'browserconnection'] as const) {
    assert.equal(toolboxSectionWorks(section, UNKNOWN_READINESS), true, `${section} reste visible si on ne sait pas`)
  }
  assert.equal(toolboxSectionWorks('skills', { ...UNKNOWN_READINESS, sandbox: false }), false)
  assert.equal(toolboxSectionWorks('skills', { ...UNKNOWN_READINESS, sandbox: true }), true)
  assert.equal(toolboxSectionWorks('browserconnection', { ...UNKNOWN_READINESS, browser: false }), false)
  assert.equal(toolboxSectionWorks('mcp', { ...UNKNOWN_READINESS, sandbox: false, browser: false }), true)
})

test('ce que savent faire les agents : ordre et textes présents', () => {
  const caps = agentCapabilities({ ...UNKNOWN_READINESS, knowledge: true, webSearch: false, sandbox: null })
  assert.deepEqual(caps.map((c) => c.key), ['knowledge', 'documents', 'webSearch', 'files'])
  assert.deepEqual(caps.map((c) => c.state), ['ready', 'ready', 'setup', 'unknown'])
  for (const cap of caps) {
    assert.equal(typeof fr.toolbox.capabilities[cap.key].title, 'string')
    assert.equal(typeof en.toolbox.capabilities[cap.key].desc, 'string')
    if (cap.setup) {
      assert.equal(typeof fr.setupLinks[cap.setup], 'string')
      assert.equal(typeof en.setupLinks[cap.setup], 'string')
    }
  }
})

test('textes de l\'Espace IA : mêmes clés en français et en anglais, sans caractère réservé de vue-i18n', () => {
  const keys = (node: unknown, prefix = ''): string[] => typeof node === 'string'
    ? [prefix]
    : Object.entries(node as Record<string, unknown>).flatMap(([k, v]) => keys(v, prefix ? `${prefix}.${k}` : k))
  assert.deepEqual(keys(en).sort(), keys(fr).sort())
  const strings = (node: unknown): string[] => typeof node === 'string'
    ? [node]
    : Object.values(node as Record<string, unknown>).flatMap(strings)
  for (const text of [...strings(fr), ...strings(en)]) {
    assert.ok(!/[@|$]/.test(text), text)
    // Seules les interpolations connues sont permises.
    for (const m of text.matchAll(/\{([^}]*)\}/g)) assert.ok(['needs', 'name'].includes(m[1]), text)
  }
})
