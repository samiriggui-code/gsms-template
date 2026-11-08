/**
 * Modèles d'automatisations de l'Espace IA.
 *
 * Une automatisation fait tourner l'assistant de l'espace à heure fixe, au nom de la personne qui la crée
 * (internal/application/service/automation_runner.go) : aucun identifiant d'agent n'est demandé. Les modèles
 * ne s'appuient que sur ce qui existe déjà côté serveur : la recherche dans les bases de connaissances de
 * l'espace et la recherche web quand un fournisseur est configuré.
 *
 * Tous les modèles sont en lecture seule (access_level « read_only ») : une exécution sans personne devant
 * l'écran ne modifie rien. Une appli bâtie sur le socle ajoute ses propres modèles à cette liste.
 *
 * Le modèle ne fait que préremplir l'éditeur : la personne relit, ajuste et enregistre elle-même.
 */
import type { AutomationInput } from '@/api/automation'

export type TemplateLocale = 'fr' | 'en'

/** Ce dont un modèle a besoin pour donner un résultat utile. */
export type TemplateNeed = 'knowledge' | 'webSearch'

export interface AutomationTemplate {
  /** Identifiant stable (aussi la clé des textes : espaceIa.automations.templates.<id>). */
  id: string
  icon: string
  /** Indispensable : sans lui, le modèle ne peut rien produire. */
  requires: TemplateNeed[]
  /** Utile mais facultatif : le résultat est plus pauvre sans lui. */
  optional: TemplateNeed[]
  /** Fuseau par défaut, à ajuster dans l'éditeur. */
  timezone: string
  /** Expression cron à cinq champs (minute en premier). */
  cron: string
  carryLastResult: boolean
  maxDurationMinutes: number
  /** Notification « brief prêt » avec lecture à voix haute à chaque exécution réussie (announce_by_voice). */
  announceByVoice: boolean
  name: Record<TemplateLocale, string>
  description: Record<TemplateLocale, string>
  instruction: Record<TemplateLocale, string>
}

// Rappels communs, repris dans chaque consigne.
const GUARD_FR =
  'Règles à respecter :\n' +
  '- N\'invente aucune donnée : si une information manque ou si un outil ne répond pas, dis-le simplement.\n' +
  '- Ne modifie rien : cette tâche est en lecture seule.\n' +
  '- Commence le document par la mention « Document préparé automatiquement, à relire par une personne avant ' +
  'toute diffusion. »'

const GUARD_EN =
  'Rules:\n' +
  '- Do not invent any data: if information is missing or a tool does not answer, say so plainly.\n' +
  '- Do not change anything: this task is read-only.\n' +
  '- Start the document with the line "Prepared automatically, to be reviewed by a person before it is shared."'

const FILE_FR = (file: string) =>
  `Si tu peux enregistrer des fichiers, enregistre la note au format Markdown sous le nom « ${file} » ` +
  '(date du jour ; elle apparaîtra dans Productions) ; sinon, donne-la directement dans ta réponse.'
const FILE_EN = (file: string) =>
  `If you can save files, save the note as Markdown named "${file}" (today's date; it will appear in ` +
  'Productions); otherwise, give it directly in your answer.'

export const AUTOMATION_TEMPLATES: readonly AutomationTemplate[] = [
  {
    id: 'briefMatin',
    icon: 'sunny',
    requires: ['knowledge'],
    optional: ['webSearch'],
    timezone: 'Europe/Paris',
    cron: '0 7 * * 1-5',
    carryLastResult: true,
    maxDurationMinutes: 15,
    announceByVoice: true,
    name: {
      fr: 'Brief du matin',
      en: 'Morning brief',
    },
    description: {
      fr: 'Chaque jour ouvré à 7 h, le point à écouter ou à lire : ce qui est nouveau dans vos bases de ' +
        'connaissances depuis le dernier brief.',
      en: 'Every weekday at 7 am, the briefing to listen to or read: what is new in your knowledge bases since ' +
        'the last brief.',
    },
    instruction: {
      fr: 'Prépare le brief du matin, à la date du {{now}}. Il sera lu à voix haute : phrases courtes, pas de ' +
        'tableau, 250 mots au plus, le plus important d\'abord.\n\n' +
        'Cherche dans les bases de connaissances de l\'espace les documents ajoutés ou modifiés depuis le dernier ' +
        'brief ({{last_success_at}} ; sinon depuis hier) et résume ce qui mérite d\'être su. Si la recherche web ' +
        'est disponible, ajoute au plus trois actualités en lien avec ces sujets, avec leur source. Pour chaque ' +
        'point, une phrase. S\'il n\'y a rien de nouveau, dis-le en une phrase. Termine par « Voulez-vous que je ' +
        'détaille un point ? ».\n\n' + GUARD_FR,
      en: 'Prepare the morning brief, as of {{now}}. It will be read aloud: short sentences, no table, 250 words ' +
        'at most, most important first.\n\n' +
        'Search the workspace knowledge bases for documents added or changed since the last brief ' +
        '({{last_success_at}}; otherwise since yesterday) and summarise what is worth knowing. If web search is ' +
        'available, add at most three news items related to these topics, with their source. One sentence per ' +
        'point. If nothing is new, say so in one sentence. End with "Would you like me to go into any ' +
        'point?".\n\n' + GUARD_EN,
    },
  },
  {
    id: 'veilleHebdo',
    icon: 'browse',
    requires: [],
    optional: ['knowledge', 'webSearch'],
    timezone: 'Europe/Paris',
    cron: '0 8 * * 1',
    carryLastResult: true,
    maxDurationMinutes: 20,
    announceByVoice: true,
    name: {
      fr: 'Veille hebdomadaire',
      en: 'Weekly watch',
    },
    description: {
      fr: 'Chaque lundi à 8 h, une note de veille à relire : nouveautés de vos bases de connaissances et, si la ' +
        'recherche web est configurée, actualités de vos sujets.',
      en: 'Every Monday at 8 am, a watch note to review: what is new in your knowledge bases and, when web ' +
        'search is configured, news on your topics.',
    },
    instruction: {
      fr: 'Prépare la note de veille de la semaine.\n\n' +
        'Étapes :\n' +
        '1. Cherche dans les bases de connaissances de l\'espace les documents ajoutés depuis la dernière exécution ' +
        'réussie ({{last_success_at}} ; si cette date est vide, sur les 7 derniers jours).\n' +
        '2. Si la recherche web est disponible, cherche les actualités de la semaine écoulée sur ces mêmes sujets.' +
        '\n\n' +
        'Rédige une note courte. Pour chaque nouveauté : titre, date, source (lien ou document), ce que ça change, ' +
        'et une action proposée, présentée comme une proposition à valider. S\'il n\'y a rien de nouveau, dis-le ' +
        'en une phrase.\n\n' + FILE_FR('veille-AAAA-MM-JJ.md') + '\n\n' + GUARD_FR,
      en: 'Prepare this week\'s watch note.\n\n' +
        'Steps:\n' +
        '1. Search the workspace knowledge bases for documents added since the last successful run ' +
        '({{last_success_at}}; if this date is empty, over the last 7 days).\n' +
        '2. If web search is available, look for news from the past week on the same topics.\n\n' +
        'Write a short note. For each new item: title, date, source (link or document), what it changes, and a ' +
        'proposed action, presented as a proposal to approve. If nothing is new, say so in one sentence.\n\n' +
        FILE_EN('watch-YYYY-MM-DD.md') + '\n\n' + GUARD_EN,
    },
  },
]

/** Langue des textes d'un modèle : français par défaut, anglais pour une interface anglaise. */
export function templateLocale(locale: string | null | undefined): TemplateLocale {
  return String(locale ?? '').toLowerCase().startsWith('en') ? 'en' : 'fr'
}

/** Ce que l'espace offre, tel que l'API le rend ; null quand on ne sait pas (lecture échouée ou en cours). */
export interface TemplateContext {
  /** Au moins une base de connaissances visible. */
  knowledge: boolean | null
  /** Au moins un fournisseur de recherche web configuré. */
  webSearch: boolean | null
}

export interface TemplateAvailability {
  /** Faux seulement quand un besoin indispensable est connu comme absent. */
  usable: boolean
  /** Besoins indispensables absents. */
  missing: TemplateNeed[]
  /** Besoins facultatifs absents : le résultat sera plus pauvre. */
  limited: TemplateNeed[]
}

/** Disponibilité d'un modèle : un besoin inconnu (null) ne bloque pas, le serveur garde le dernier mot. */
export function templateAvailability(template: AutomationTemplate, ctx: TemplateContext): TemplateAvailability {
  const missing = template.requires.filter((need) => ctx[need] === false)
  const limited = template.optional.filter((need) => ctx[need] === false)
  return { usable: missing.length === 0, missing, limited }
}

/** Brouillon d'automatisation prérempli par le modèle, dans la langue de l'interface. */
export function templateDraft(template: AutomationTemplate, locale: string | null | undefined): AutomationInput {
  const lang = templateLocale(locale)
  return {
    name: template.name[lang],
    description: template.description[lang],
    model_id: '',
    instruction: template.instruction[lang],
    trigger: { type: 'cron', expr: template.cron, timezone: template.timezone },
    session_mode: 'per_run',
    carry_last_result: template.carryLastResult,
    misfire_policy: 'run_once',
    overlap_policy: 'skip',
    access_level: 'read_only',
    approval_timeout_minutes: 1440,
    limits: { max_duration_minutes: template.maxDurationMinutes },
    notify_on_success: true,
    announce_by_voice: template.announceByVoice,
  }
}
