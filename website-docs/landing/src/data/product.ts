/** Contenu produit GsKnora de la landing (textes, liens vers la doc, captures). */
export const docs = "/docs/";
export const guide = (path: string) => `${docs}${path}.html`;

export type GalleryShot = { label?: string; icon?: string; image: string; alt: string };
export type GallerySlide = { name: string; icon: string; title: string; description: string; link?: string; shots: GalleryShot[] };
type SlideSource = { name: string; icon: string; image: string; alt: string; title: string; description: string; link?: string };
const toSlide = ({ image, alt, ...slide }: SlideSource): GallerySlide => ({ ...slide, shots: [{ image, alt }] });

/** Ce que GsKnora apporte à une entreprise : chaque point renvoie à une fonction réelle et à sa page de doc. */
export const benefits = [
  { icon: "sources", title: "Une IA qui connaît votre entreprise", text: "Elle répond à partir de vos documents : PDF, Word, Excel, pages web, Confluence, SharePoint ou Google Drive. Chaque réponse cite ses sources, vérifiables en un clic.", link: guide("03-features/02-knowledge-base"), cta: "Bases de connaissances" },
  { icon: "agent", title: "Des agents qui travaillent pour vous", text: "Un agent par métier cherche dans vos bases, lit les pièces jointes, analyse des tableaux et appelle vos outils MCP. Il demande votre accord avant toute action sensible.", link: guide("03-features/07-agent"), cta: "Agents" },
  { icon: "history", title: "Des tâches qui se font toutes seules", text: "Veille du lundi, synthèse du matin, rapport du vendredi, relances : les automatisations planifiées rédigent une note à relire et vous préviennent du résultat.", link: guide("03-features/27-automations"), cta: "Automatisations" },
  { icon: "mic", title: "L’IA là où sont vos équipes et vos clients", text: "Dans l’application, sur iPhone, en conversation vocale, dans une bulle de chat sur votre site, sur WhatsApp et les messageries, ou par API.", link: guide("03-features/30-voice"), cta: "Voix et canaux" },
  { icon: "shield", title: "La maîtrise de la qualité et des coûts", text: "Garde-fous sur chaque échange, évaluations avant chaque changement de modèle, avis des utilisateurs, coût de chaque réponse et plafond de dépense mensuel.", link: guide("03-features/33-costs"), cta: "Pilotage" },
  { icon: "palette", title: "À vos couleurs", text: "Chaque espace choisit son thème en un clic : couleurs, arrondis et police, jusqu’à la bulle de chat du site. Clair ou sombre, au choix de chacun.", link: guide("03-features/36-interface"), cta: "Interface et thèmes" },
  { icon: "cloud", title: "Vos données restent chez vous", text: "Une instance par entreprise, hébergée en France ou sur votre serveur. Les grands modèles du marché ou un modèle local, au choix. Droits par rôle et espaces séparés.", link: guide("01-getting-started/02-installation"), cta: "Déploiement" },
];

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

export const experienceSlides: GallerySlide[] = [
  { name: "Conversation", icon: "agent", title: "Une réponse que l’on peut vérifier", description: "Le raisonnement de l’agent et les recherches faites dans vos bases se déplient au-dessus de la réponse. Sous chaque réponse : copier, lire à voix haute, donner un avis.", link: guide("03-features/18-chat-experience"), shots: [
    { label: "Raisonnement", image: "gs-chat", alt: "Réponse d’un agent avec son raisonnement déplié : recherche dans la base de connaissances, résultats trouvés, puis liste de contrôle" },
    { label: "Mode sombre", image: "gs-dark", alt: "La même conversation en mode sombre" },
  ] },
  { name: "Conversation vocale", icon: "mic", title: "Parler à votre assistant", description: "Une orbe aux couleurs de votre thème écoute, réfléchit puis répond à voix haute. La réponse s’écrit aussi dans la conversation. Sur ordinateur comme sur iPhone.", link: guide("03-features/30-voice"), shots: [
    { image: "gs-voice", alt: "Conversation vocale : orbe animée, état « J’écoute… », boutons micro et fin de conversation" },
  ] },
  { name: "Thèmes", icon: "palette", title: "L’interface aux couleurs de chaque client", description: "L’administrateur choisit le thème de l’espace parmi huit modèles ou importe le sien. Tout suit : écrans, logo, bulle de chat du site.", link: guide("03-features/36-interface"), shots: [
    { label: "Sélecteur", image: "gs-themes", alt: "Paramètres généraux : sélecteur de thèmes de l’espace avec huit modèles" },
    { label: "Thème Nature", image: "gs-theme-nature", alt: "Liste des bases de connaissances avec le thème Nature appliqué" },
  ] },
];

export const pilotageSlides: GallerySlide[] = [
  { name: "Garde-fous", icon: "shield", image: "gs-guardrails", title: "Des contrôles locaux sur chaque échange", description: "Tentatives de détournement, données personnelles masquées, fuite du prompt système et termes refusés. Commencez en « Journaliser seulement », puis bloquez quand vous êtes prêt.", alt: "Paramètres des garde-fous : mode Journaliser seulement, détection des détournements, masquage des données personnelles et termes refusés", link: guide("03-features/31-guardrails") },
  { name: "Évaluations", icon: "search", image: "gs-pilotage-evaluations", title: "Mesurer la qualité avant de changer de modèle", description: "Un jeu de questions avec les réponses attendues, rejoué sur un agent. Sources retrouvées, couverture, note d’un modèle juge : comparez deux campagnes côte à côte.", alt: "Page Pilotage, onglet Évaluations : jeux de questions et résultat de la dernière campagne", link: guide("03-features/32-test-sets") },
  { name: "Coûts et usage", icon: "trace", image: "gs-pilotage-costs", title: "Savoir ce que coûte chaque réponse", description: "Jetons, coût estimé et délai de réponse sur 7, 30 ou 90 jours, par modèle, par agent et par canal. Les prix des modèles se règlent dans les paramètres.", alt: "Page Pilotage, onglet Coûts et usage : coût estimé, jetons, réponses, délai et histogramme par jour", link: guide("03-features/33-costs") },
].map(toSlide);
