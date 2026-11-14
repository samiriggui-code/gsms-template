# Nouveautés de GsKnora

GsKnora évolue par petites livraisons. Cette page résume ce qu'apporte chacune ; le détail est dans la page de chaque fonction.

## Novembre 2026 : nouvelle interface, thèmes et voix

<Screenshot
  src="/screenshots/introduction-overview.png"
  caption="GsKnora en novembre 2026 : interface shadcn-vue, thème Claude, réponse d’un agent avec son raisonnement"
  hint="Thème par défaut de l’espace." />

- **[Nouvelle interface](../03-features/36-interface.md)** : tous les écrans refaits en composants shadcn-vue (Tailwind, icônes Lucide), au rendu sobre : réponses sans bulle en police serif, zone de saisie en carte arrondie, fenêtres qui s’ouvrent en douceur, feuilles qui montent du bas sur téléphone. TDesign est retiré.
- **[Thème de couleurs par espace](../03-features/36-interface.md#theme-espace)** : l’administrateur choisit en un clic parmi huit thèmes (Claude par défaut, GsKnora, Modern Minimal, Vercel, Ocean Breeze, Nature, Amethyst Haze, Caffeine), ou importe un thème tweakcn. Tout suit : écrans, logo, icônes, bulle de chat du site. L’Assistant sait aussi changer le thème.
- **[Bas de la barre latérale](../03-features/36-interface.md#barre-laterale)** : menu du compte, bouton clair/sombre, drapeau de langue FR/EN et cloche des notifications.
- **[Profil utilisateur](../03-features/36-interface.md#profil)** refait : photo, nom complet, poste, service, téléphone et « À propos ».
- **[Conversation vocale](../03-features/30-voice.md#conversation-vocale)** avec une orbe animée aux couleurs du thème (écoute, réflexion, parole), et **dictée** avec une onde qui suit la voix.
- **[Réponses plus lisibles](../03-features/18-chat-experience.md)** : raisonnement de l’agent et recherches consultées repliés au-dessus de la réponse, sources en pastille.
- **[Sur iPhone](../03-features/36-interface.md#mobile)** : zone de saisie collée en bas, menu replié, listes en cartes.
- **[Rechargement automatique après une mise à jour](../03-features/36-interface.md#mise-a-jour)** : plus de page sans mise en forme dans un onglet resté ouvert.
- **Plus aucun bleu** hérité : icône, logo, bulle de chat du site et écrans suivent le thème de l’espace.
- **[Modèle de secours](../03-features/06-models.md#modele-de-secours), plafond de dépense mensuel et termes refusés dans les réponses** : voir aussi [Coûts et usage](../03-features/33-costs.md) et [Garde-fous](../03-features/31-guardrails.md).
- **Image de l’application allégée** : bac à sable retiré, service d’analyse de documents allégé et partagé.

## Pilotage de la qualité et des coûts

- **[Garde-fous](../03-features/31-guardrails.md)** : chaque question et chaque réponse, sur tous les canaux, est contrôlée (tentatives de détournement, termes refusés, données personnelles, fuite du prompt système). Mode « Journaliser seulement » par défaut, avec un journal des incidents ; le mode « Bloquer » refuse sans appeler le modèle.
- **[Évaluations](../03-features/32-test-sets.md)** : jeux de questions de référence posées à un agent comme dans un vrai chat, avec sources retrouvées, couverture de la réponse attendue et note par IA en option. Les campagnes restent en base et se comparent question par question.
- **[Coûts et usage](../03-features/33-costs.md)** : jetons, coûts estimés et temps de réponse par jour, modèle, agent et canal, avec une grille de prix par modèle.
- **[Retours sur les réponses](../03-features/35-retours.md)** : pouce haut ou bas sous chaque réponse, avec commentaire et bonne réponse ; revue dans Pilotage, puis ajout aux questions de test ou à une FAQ.

## Documents et recherche

- Lecture des scans en français par défaut avec [Docling](../03-features/03-document-parsing.md), mode rapide au choix, et Mistral OCR en option.
- Moteurs d'analyse hébergés hors d'Europe masqués de l'interface.

## Assistant, agents et automatisations

- [Assistant GsKnora](../03-features/26-weknora-assistant.md) qui répond sur le produit et agit avec vos droits, [collaboration entre agents](../03-features/26-weknora-assistant.md#collaboration), [automatisations](../03-features/27-automations.md) planifiées et [permissions d'exécution](../03-features/28-agent-permissions.md).
- [Mémoire](../03-features/23-memory.md) partagée par équipe et par agent, et projets avec fiche tenue à jour.
- [Réunions](../03-features/29-meetings.md) Teams, Zoom et Google Meet : transcriptions importées dans la base.
- [Conversation vocale](../03-features/30-voice.md).

## Pour la France

- Interface, assistant, prompts et documentation en français, anglais en second.
- Canal WhatsApp ; messageries, sources et fournisseurs propres à la Chine masqués par défaut.
- Fournisseurs mis en avant : Ollama en local, Anthropic (Claude), Mistral, OpenRouter et ElevenLabs pour la voix.
