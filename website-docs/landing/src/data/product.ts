/** Contenu produit GsKnora de la landing (textes, liens vers la doc, captures). */
export const docs = "/docs/";
export const guide = (path: string) => `${docs}${path}.html`;

export type GalleryShot = { label?: string; icon?: string; image: string; alt: string };
export type GallerySlide = { name: string; icon: string; title: string; description: string; link?: string; shots: GalleryShot[] };
type SlideSource = { name: string; icon: string; image: string; alt: string; title: string; description: string; link?: string };
const toSlide = ({ image, alt, ...slide }: SlideSource): GallerySlide => ({ ...slide, shots: [{ image, alt }] });

export const modes = [
  { number: "01", icon: "search", label: "RAG", title: "Des réponses étayées par vos documents", description: "Recherche sémantique et par mots-clés dans vos bases de connaissances. Chaque réponse cite ses sources : un clic sur une citation ouvre le passage d’origine.", tags: ["Recherche hybride", "Citation à la source", "Bases par équipe"], link: guide("03-features/05-retrieval-engines"), related: [
    { label: "Citations et sources", href: guide("03-features/18-chat-experience") },
  ] },
  { number: "02", icon: "agent", label: "Agent", title: "Accomplir des tâches avec vos connaissances", description: "Des agents spécialisés par métier lisent les pièces jointes, cherchent dans la base, appellent des outils MCP et mènent une tâche en plusieurs étapes, avec mémoire et automatisations planifiées.", tags: ["Agents par métier", "Outils MCP", "Automatisations", "Mémoire longue durée"], link: guide("03-features/07-agent"), related: [
    { label: "Automatisations", href: guide("03-features/27-automations") },
  ] },
  { number: "03", icon: "shield", label: "Pilotage", title: "Garder la main sur la qualité et les coûts", description: "Garde-fous sur chaque question et chaque réponse, campagnes d’évaluation pour mesurer la qualité des agents, tableau de bord des coûts et de l’usage par modèle, agent et canal.", tags: ["Garde-fous", "Évaluations", "Coûts et usage"], link: guide("03-features/31-guardrails"), related: [
    { label: "Évaluations", href: guide("03-features/32-test-sets") },
    { label: "Coûts et usage", href: guide("03-features/33-costs") },
  ] },
];

export const workSlides: GallerySlide[] = [
  { name: "Bases de connaissances", icon: "sources", image: "gs-knowledge-bases", title: "Une base par sujet, partagée avec l’équipe", description: "Qualité, catalogue, RH, support : importez vos documents, GsKnora les découpe et les indexe. Chaque espace de travail garde ses propres bases et ses droits.", alt: "Liste des bases de connaissances de l’espace Global IT : Qualiopi, catalogue de formations, RH, support clients, infogérance, commercial", link: guide("03-features/02-knowledge-base") },
  { name: "Agents", icon: "agent", image: "gs-agents", title: "Un agent par métier", description: "Un assistant Qualiopi, un agent support : chacun a ses bases, ses consignes et ses outils. Créez-les à la main ou en le demandant à l’assistant.", alt: "Liste des agents : Réponse rapide, Assistant Qualiopi et Support clients avec leur description", link: guide("03-features/07-agent") },
  { name: "Automatisations", icon: "history", image: "gs-automations", title: "Des tâches planifiées, en lecture seule par défaut", description: "Veille réglementaire du lundi, rapport du support le vendredi, relances chaque matin : l’assistant rédige une note à relire et vous prévient du résultat.", alt: "Page Automatisations : modèles prêts à l’emploi et trois automatisations actives avec leur horaire", link: guide("03-features/27-automations") },
].map(toSlide);

export const pilotageSlides: GallerySlide[] = [
  { name: "Garde-fous", icon: "shield", image: "gs-guardrails", title: "Des contrôles locaux sur chaque échange", description: "Tentatives de détournement, données personnelles masquées, fuite du prompt système et termes refusés. Commencez en « Journaliser seulement », puis bloquez quand vous êtes prêt.", alt: "Paramètres des garde-fous : mode Journaliser seulement, détection des détournements, masquage des données personnelles et termes refusés", link: guide("03-features/31-guardrails") },
  { name: "Évaluations", icon: "search", image: "gs-pilotage-evaluations", title: "Mesurer la qualité avant de changer de modèle", description: "Un jeu de questions avec les réponses attendues, rejoué sur un agent. Sources retrouvées, couverture, note d’un modèle juge : comparez deux campagnes côte à côte.", alt: "Page Pilotage, onglet Évaluations : jeux de questions et résultat de la dernière campagne", link: guide("03-features/32-test-sets") },
  { name: "Coûts et usage", icon: "trace", image: "gs-pilotage-costs", title: "Savoir ce que coûte chaque réponse", description: "Jetons, coût estimé et délai de réponse sur 7, 30 ou 90 jours, par modèle, par agent et par canal. Les prix des modèles se règlent dans les paramètres.", alt: "Page Pilotage, onglet Coûts et usage : coût estimé, jetons, réponses, délai et histogramme par jour", link: guide("03-features/33-costs") },
].map(toSlide);
