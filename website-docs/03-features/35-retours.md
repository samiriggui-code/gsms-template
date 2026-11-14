# Retours sur les réponses (pouce haut / bas)

Sous chaque réponse d'un agent, deux boutons permettent de dire si la réponse est bonne ou à améliorer. Les retours sont relus dans **Pilotage → Retours**, puis transformés en questions de test ou en entrées de FAQ : ce que signalent les utilisateurs nourrit directement les [évaluations](32-test-sets.md) et la base de connaissances.

## Dans une conversation

- **Pouce haut** : la réponse est bonne. Un second clic retire l'avis.
- **Pouce bas** : une fenêtre s'ouvre avec un commentaire (« information fausse, source manquante… ») et, en option, la bonne réponse écrite par l'utilisateur. On peut y revenir pour modifier ou retirer l'avis.

Chaque membre a un seul avis par réponse ; le changer remet le retour « À traiter ». Les boutons ne sont pas affichés dans les assistants intégrés à un site (widget).

Au moment du retour, la question posée, la réponse et les titres des sources citées sont copiés : la revue garde son contexte même si la conversation est supprimée ensuite.

## Revue dans Pilotage

<Screenshot
  src="/screenshots/pilotage-feedback.png"
  caption="Pilotage → Retours : pouces haut et bas, commentaire, agent et état de chaque retour"
  hint="Filtres par avis, état et agent." />

Page **Pilotage → Retours**, réservée aux administrateurs de l'espace. En haut, le nombre de pouces haut, de pouces bas et de retours à traiter. La liste se filtre par avis, par état (à traiter, ajouté aux tests, ajouté à une FAQ, ignoré) et par agent.

Un clic sur un retour ouvre son détail : question, réponse, sources, commentaire et réponse corrigée. La **réponse de référence** est préremplie avec la correction de l'utilisateur, sinon avec la réponse elle-même si elle a été jugée bonne ; elle reste modifiable. Trois actions :

| Action | Effet |
| --- | --- |
| **Ajouter aux questions de test** | Ajoute la question au jeu choisi, avec la réponse de référence comme réponse attendue (4 000 caractères au plus). Pour une réponse jugée bonne, ses sources deviennent les sources attendues. Limite de 100 questions par jeu. |
| **Ajouter à la FAQ** | Crée une entrée dans la base FAQ choisie : la question comme question standard, la réponse de référence comme réponse. Une réponse de référence est obligatoire. |
| **Ignorer** / **Remettre à traiter** | Range le retour sans rien créer, ou le remet dans la file. |

## API

| Méthode | Route | Rôle |
| --- | --- | --- |
| `PUT` | `/api/v1/sessions/:id/messages/:message_id/feedback` | Donner ou changer son avis : `{"rating": 1 ou -1, "comment": "", "corrected_answer": ""}` |
| `DELETE` | `/api/v1/sessions/:id/messages/:message_id/feedback` | Retirer son avis |
| `GET` | `/api/v1/sessions/:id/feedback` | Ses avis dans une conversation |
| `GET` | `/api/v1/feedback?rating=&status=&agent_id=&page=&page_size=` | Liste des retours de l'espace (administrateurs) |
| `POST` | `/api/v1/feedback/:id/eval` | `{"set_id": "...", "answer": ""}` |
| `POST` | `/api/v1/feedback/:id/faq` | `{"knowledge_base_id": "...", "answer": ""}` |
| `POST` | `/api/v1/feedback/:id/status` | `{"status": "dismissed"}` ou `{"status": "new"}` |

Les routes de conversation demandent un accès en lecture à la conversation (clé API : capacité chat). Les routes de revue demandent le rôle administrateur (clé API : capacité évaluations).

Les retours sont stockés dans la table `message_feedback` (migration 000144, SQLite 000061).
