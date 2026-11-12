# Nouveautés de GsKnora

GsKnora évolue par petites livraisons. Cette page résume ce qu'apporte chacune ; le détail est dans la page de chaque fonction.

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
