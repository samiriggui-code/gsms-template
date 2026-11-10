/**
 * Exemples de productions : la demande à copier dans une conversation. Chaque demande rappelle que le document
 * est à relire par une personne.
 */
import { templateLocale, type TemplateLocale } from './automationTemplates'

export interface ProductionExample {
  /** Clé des textes : espaceIa.productions.examples.<id>. */
  id: 'noteVeille' | 'synthese' | 'compteRendu' | 'premiereVersion'
  icon: string
  prompt: Record<TemplateLocale, string>
}

const REVIEW_FR = ' Commence par la mention « Document préparé par l\'IA, à relire par une personne ». ' +
  'Enregistre le résultat dans un fichier si tu le peux.'
const REVIEW_EN = ' Start with the line "Prepared by AI, to be reviewed by a person". ' +
  'Save the result as a file if you can.'

export const PRODUCTION_EXAMPLES: readonly ProductionExample[] = [
  {
    id: 'noteVeille',
    icon: 'browse',
    prompt: {
      fr: 'Rédige une note de veille à partir des documents de nos bases de connaissances : nouveautés, source ' +
        'de chacune, ce qui change pour nous, actions proposées (à valider).' + REVIEW_FR,
      en: 'Write a watch note from the documents in our knowledge bases: what is new, the source of each item, ' +
        'what changes for us, proposed actions (to approve).' + REVIEW_EN,
    },
  },
  {
    id: 'synthese',
    icon: 'chart-bar',
    prompt: {
      fr: 'Prépare une synthèse des documents sur le sujet ci-dessous : points clés, ce qui manque, questions ' +
        'à trancher.\n\n[votre sujet]' + REVIEW_FR,
      en: 'Prepare a summary of the documents on the topic below: key points, what is missing, questions to ' +
        'settle.\n\n[your topic]' + REVIEW_EN,
    },
  },
  {
    id: 'compteRendu',
    icon: 'chat-message',
    prompt: {
      fr: 'À partir des notes ci-dessous, rédige le compte rendu de notre réunion : participants, points ' +
        'abordés, décisions, actions avec responsable et échéance.\n\n[collez vos notes ici]' + REVIEW_FR,
      en: 'From the notes below, write the minutes of our meeting: attendees, topics, decisions, actions with ' +
        'owner and due date.\n\n[paste your notes here]' + REVIEW_EN,
    },
  },
  {
    id: 'premiereVersion',
    icon: 'book-open',
    prompt: {
      fr: 'Propose une première version du document ci-dessous, en t\'appuyant sur nos bases de connaissances. ' +
        'Signale ce qui doit être vérifié.\n\n[titre et objet du document]' + REVIEW_FR,
      en: 'Draft a first version of the document below, based on our knowledge bases. Flag what must be ' +
        'checked.\n\n[document title and purpose]' + REVIEW_EN,
    },
  },
]

export function examplePrompt(example: ProductionExample, locale: string | null | undefined): string {
  return example.prompt[templateLocale(locale)]
}
