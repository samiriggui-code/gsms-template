# Import de sources de données (Data Source)

Les sources de données synchronisent en continu le contenu de Notion, Confluence, GitLab et d’autres plateformes vers une base de connaissances. Une fois la connexion établie, les ajouts et modifications peuvent être récupérés selon un planning ; les suppressions côté source sont traitées selon la configuration de synchronisation.

La configuration se fait au niveau de la base de connaissances : ouvrez les paramètres d’édition de la cible, onglet « Sources de données », créez une connexion, renseignez les identifiants, puis choisissez le périmètre et la périodicité. La première synchronisation récupère l’intégralité du contenu ; les suivantes s’appuient sur les capacités du connecteur pour une mise à jour incrémentale.

<Screenshot
  src="/screenshots/datasource-sync.png"
  caption="Sources de données : liste des connexions et état de sync"
  hint="Liste des sources configurées (type, base cible, dernière sync, statut) et accès aux journaux de synchronisation." />

Le connecteur lit le contenu externe, le planificateur déclenche la sync, la couche service compare les changements et alimente la base de connaissances.

## Établir une connexion et synchroniser

1. Ouvrez les paramètres « Sources de données » de la base cible en tant qu’administrateur de l’espace.
2. Choisissez un connecteur, renseignez les identifiants et testez la connexion jusqu’à pouvoir lister les ressources voulues.
3. Définissez le périmètre et la planification, enregistrez, puis lancez la première synchronisation.
4. Consultez l’état et les journaux pour vérifier créations, mises à jour, ignorés et échecs.

La mise à jour des identifiants exige une configuration complète, validée en ligne. Mettre en pause arrête les syncs planifiées ; la reprise réenregistre le cron.

`sync_schedule` utilise une expression cron à six champs (avec secondes), par ex. `0 0 */6 * * *` toutes les six heures ; une chaîne vide = sync manuelle uniquement. Création, édition et reprise valident l’expression ; une valeur invalide renvoie HTTP 400 sans modifier la config ni les tâches existantes. Pour une source historique avec expression invalide, corrigez ou videz l’expression avant de reprendre.

## Choisir un connecteur

| Connecteur | Identifiant | Objets synchronisés |
| --- | --- | --- |
| Notion | `notion` | Pages et bases |
| Confluence | `confluence` | Pages (Server / Data Center ou Cloud) |
| GitLab | `gitlab` | Répertoires sur branche/tag choisis |
| Seafile | `seafile` | Dossiers et fichiers du dépôt |
| SharePoint / OneDrive | `onedrive` | Dossiers et fichiers d’une bibliothèque SharePoint (fichiers Teams compris) |
| Google Drive | `google_drive` | Dossiers, Drive partagés et fichiers, Docs/Sheets/Slides exportés en Office |
| Site web (sitemap) | `web_crawler` | Pages publiques d’un site listées dans son sitemap, robots.txt respecté |
| RSS / Atom | `rss` | Articles de flux |

Formats, authentification et détection de suppressions : section référence ci-dessous.

## Vérifier les changements et les échecs

La première sync récupère le périmètre sélectionné ; les suivantes s’appuient sur le curseur et les métadonnées de modification du connecteur. La détection de suppressions dépend du connecteur et de la config ; la rotation naturelle des flux RSS ne compte pas comme suppression source. En cas d’échec, consultez d’abord le journal (identifiants, visibilité des ressources, erreurs d’analyse), retestez la connexion puis relancez.

## Référence connecteurs et API

### Détail des implémentations

#### Comparaison des capacités

| | Notion | RSS / Atom |
| --- | --- | --- |
| Code | `connector/notion/` | `connector/rss/` |
| Type | `notion` | `rss` |
| Auth | Token intégration interne (`api_key`) | Aucune ou en-têtes `auth_headers` |
| Identifiants | `api_key` (`base_url` dans Settings) | `auth_headers` (secret) ; `feed_urls` dans Settings |
| Modèle ressource | Arbre pages/bases (parent en une passe) | Une ressource par URL de flux |
| Contenu | Blocks → MD ; bases → tableaux | Readability → HTML→MD |
| Incrémental | `last_edited_time` (`PageEditTimes`) | Empreinte flux + SHA-256 contenu |
| Suppressions | Oui (distinction source vs décochage) | Non (rotation naturelle du flux) |
| Sync streaming reprise | Non | Non |
| Rate limit | — | — |
| Échec partiel | Skip page + log | `PartialFetchError` par flux |

#### GitLab (`connector/gitlab/`)

`base_url`, `access_token`, projets/branches/chemins dans `settings.projects`. Sync streaming, diff git, suppressions si `sync_deletions`. Fichiers identiques chemins différents = entrées distinctes.

#### Seafile (`connector/seafile/`)

Token API, adresse (+ prefix), SSRF whitelist si privé. Sync `<library>/<path>`, checkpoint 50, fingerprint id+mtime+size. Échec fichier isolé ; scan dossier interrompu si `Retry-After` > 60 s. Voir [Seafile](25-seafile.md).

#### SharePoint (`connector/sharepoint/`)

Application Entra ID (ID d’annuaire, ID d’application, secret), permission d’application `Sites.Read.All`. Sync `<site - bibliothèque>/<path>`, checkpoint 50, fingerprint id+cTag+taille, téléchargement par lien pré-signé sans jeton. Voir [SharePoint / OneDrive](31-sharepoint.md).

#### Google Drive (`connector/gdrive/`)

Compte de service Google Cloud (clé JSON), portée `drive.readonly`, délégation au niveau du domaine en option. Ressources = identifiants Drive ; plusieurs dossiers par source. Empreinte version+date+MD5 par identifiant ; Docs/Sheets/Slides exportés en docx/xlsx/pptx (10 Mo max côté Google). Voir [Google Drive](32-google-drive.md).

#### Site web (`connector/webcrawler/`)

Adresses de sites (page d’accueil, rubrique ou sitemap), chemins à inclure ou exclure, plafond de pages. Sitemap trouvé via robots.txt, `/sitemap.xml` ou `/sitemap_index.xml` (index et gzip lus) ; même hôte seulement ; robots.txt et `Crawl-delay` respectés. HTML → Markdown (contenu principal), PDF et Office importés tels quels. Empreinte lastmod + hash du contenu par URL ; pas de suppression si un sitemap imbriqué est illisible ou si le plafond est atteint. Voir [Site web](34-site-web.md).

GitLab : détection delete. RSS : rotation ≠ delete.

#### Notion (`connector/notion/`)

Token interne, API `2026-03-11`. Search → arbre ; `resolveParentID` pour `data_source`. `fetchPage` récursif, bases en table MD, pièces jointes hors images inline. Incrémental : BFS + `last_edited_time` ; DB entière si un record change. Pages exclues par décochage ≠ deleted.

#### Confluence (`connector/confluence/`)

Server/DC (PAT Bearer ou Basic) ou Cloud (email + API token). Champs credentials vs Settings documentés. Sync espaces publiés, HTML→MD, incrémental par version, streaming checkpoint, garde-fous delete (80 % / 20 pages). Erreurs `confluence_*`.

#### RSS / Atom (`connector/rss/`)

`feed_urls` (Settings), `auth_headers` (Credentials). gofeed + readability ; double empreinte ; pas de delete sync ; `PartialFetchError` partiel.

### Cycle de vie et API REST

Routes dans `internal/router/routes_infra.go`, `RegisterDataSourceRoutes` (liste, détail, journaux : Viewer+ ; autres : Admin+ ; clé API : `manage_datasources` ou accès complet) :

| Méthode et chemin | Permission | Description |
| --- | --- | --- |
| `GET /api/v1/datasource/types` | Viewer | Métadonnées des connecteurs (`ListAvailableConnectors`, tri Priority) |
| `POST /api/v1/datasource/validate-credentials` | Admin | Test de connectivité sans persistance (assistant « Tester la connexion ») |
| `POST /api/v1/datasource` | Admin | Création (KB du locataire → type → Validate en ligne → DB → cron) |
| `GET /api/v1/datasource?kb_id=` | Viewer | Liste par KB (+ dernier SyncLog) |
| `GET /api/v1/datasource/:id` | Viewer | Détail |
| `PUT /api/v1/datasource/:id` | Admin | Mise à jour (identifiants ignorés ; Validate si config change ; cron) |
| `DELETE /api/v1/datasource/:id` | Admin | Soft delete + cron + annulation SyncLog en cours |
| `PUT /api/v1/datasource/:id/credentials` | Admin | Remplacement atomique des identifiants (voir [Stockage chiffré des identifiants](#stockage-chiffre-identifiants)) |
| `DELETE /api/v1/datasource/:id/credentials/:field` | Admin | Effacement (`field` = `credentials` uniquement) |
| `POST /api/v1/datasource/:id/validate` | Admin | Test sur source existante ; `status=error` ou clear |
| `GET /api/v1/datasource/:id/resources?parent_id=` | Admin | Ressources externes (lazy load) |
| `POST /api/v1/datasource/:id/resource-ancestors` | Admin | Chaîne d’ancêtres pour sélection profonde |
| `POST /api/v1/datasource/:id/sync` | Admin | Sync manuelle (SyncLog + file Asynq) |
| `POST /api/v1/datasource/:id/pause` / `resume` | Admin | Pause / reprise (+ cron) |
| `GET /api/v1/datasource/:id/logs`, `GET …/logs/:log_id` | Viewer | Historique de sync |

Tous les `:id` passent par `getOwnedDataSource` → `getOwnedKnowledgeBase` (**isolation locataire** + autorisation KB de la clé API).

```mermaid
flowchart LR
    A["Création<br/>POST /datasource"] --> B["Identifiants<br/>PUT /:id/credentials<br/>(AES-256-GCM + Validate)"]
    B --> C["Ressources<br/>GET /:id/resources<br/>(ResourceIDs dans Config)"]
    C --> D["active<br/>(cron / sync manuelle)"]
    D -- "Échec sync" --> E["error"]
    E -- "validate OK / sync OK" --> D
    D -- "POST /:id/pause" --> F["paused"]
    F -- "POST /:id/resume" --> D
    F -- "Sync manuelle possible" --> D
    D -- "DELETE /:id" --> G["Soft delete<br/>(cron retiré, SyncLog annulés)"]
```

## Référence synchronisation et stockage

### Planification (`internal/datasource/scheduler.go`)

`Scheduler` + `robfig/cron` (`cron.WithSeconds()`, expression à 6 champs). Au démarrage, `Start()` enregistre toutes les sources `active` avec `SyncSchedule`.

Le cron déclenche à **heure murale fixe** ; en multi-instances, dédoublonnage :

1. **Base** : `syncLogRepo.HasRunningSync` — pas de sync concurrente si la précédente est encore `running`.
2. **Redis** : `asynq.TaskID = "dssync:<dsID>:<yyyyMMddHHmm>"` — une seule file réussie par minute ; les autres → SyncLog `canceled` (« deduplicated »).

File : `types.QueueSync`, `MaxRetry(5)`, `Timeout(2*time.Hour)`, type `types.TypeDataSourceSync`, consommateur `ProcessSync` dans `internal/router/task.go`.

### Exécution et indexation (`datasource_service.go`)

`ProcessSync` (Asynq) — points clés :

- Source ou KB supprimée → SyncLog `canceled`, pas de retry.
- **Streaming** si `StreamingConnector` ; sinon `FetchAll` / `FetchIncremental` selon `ForceFull` / `SyncMode`.
- **Curseur streaming** (`streamStartCursor`) : full manuel sans curseur au 1er essai ; retry Asynq et incrémental reprennent au checkpoint. `FullStreamingConnector` (Seafile, Confluence) : `FetchFullStream` + baseline suppressions.
- **`applyFetchedItem` → `ingestItem`** : delete si `IsDeleted` + `sync_deletions` ; fichier → `CreateKnowledgeFromFile` ; URL → `CreateKnowledgeFromURL` ; **mise à jour = delete puis create** ; doublon → Skipped ; metadata `external_id`, `source_*_at` RFC3339.
- **Auto-tag** du nom de la source (échec non bloquant).
- **Statut** : tout en échec → `failed` ; RSS/flux partiel → `partial` ; sinon `success` (max 100 `SyncItemError`).
- Curseur persisté même en échec partiel si le connecteur le renvoie.

```mermaid
sequenceDiagram
    autonumber
    participant U as "Utilisateur / planificateur cron"
    participant H as "DataSourceHandler"
    participant S as "DataSourceService"
    participant Q as "Asynq (QueueSync)"
    participant C as "Connecteur (ex. Confluence)"
    participant EXT as "API externe"
    participant K as "KnowledgeService"
    participant DB as "PostgreSQL"

    U->>H: POST /datasource/:id/sync (ou cron)
    H->>S: ManualSync(dsID)
    S->>DB: SyncLog(status=running)
    S->>Q: Enqueue(datasource:sync, MaxRetry=5, Timeout=2h)
    Q-->>S: ProcessSync(payload)
    S->>DB: Charge DataSource / SyncLog / KB
    S->>S: ParseConfig() déchiffre identifiants
    alt "StreamingConnector (GitLab, Confluence)"
        S->>C: FetchStream(config, cursor, handler)
        loop "Éléments"
            C->>EXT: Liste / export
            EXT-->>C: Contenu (.docx, etc.)
            C->>S: handler.Emit(item)
            S->>K: CreateKnowledgeFromFile (update = delete+create)
            C->>S: handler.Checkpoint(cursor) / 50 nœuds ou 30 s
            S->>DB: LastSyncCursor + progression SyncLog
        end
        C-->>S: curseur final
    else "Connecteurs batch (Notion, RSS)"
        S->>C: FetchAll ou FetchIncremental(cursor)
        C->>EXT: Liste + contenu
        EXT-->>C: Documents / Markdown
        C-->>S: []FetchedItem + nextCursor
        loop "Chaque entrée"
            S->>K: applyFetchedItem → ingestItem
        end
    end
    S->>DB: SyncLog + DataSource (LastSyncAt, Cursor, Result)
    S->>DB: recordKBActivity
```

### Stockage chiffré des identifiants {#stockage-chiffre-identifiants}

**1. Écriture — `DataSourceConfig.ToJSON()`** (`internal/types/datasource.go`) : avec `SYSTEM_AES_KEY`, chaque valeur string de `Credentials` est chiffrée AES-256-GCM avant sérialisation (seule voie d’écriture DB).

**2. Lecture — `DataSource.ParseConfig()`** : chaîne vide ; legacy sans préfixe `enc:v1:` ; déchiffrement ou champs vidés si clé perdue (UI « identifiants non configurés »).

**3. Sous-ressource** `internal/handler/datasource_credentials.go` :

- `PUT /api/v1/datasource/:id/credentials` — remplacement total + `Validate` immédiat ;
- `DELETE …/credentials/credentials` — effacement ;
- Réponses sans secret : `{"credentials": {"configured": true/false}}`.

`UpdateDataSource` **conserve** les identifiants en base même si le body en contient ; `StripNonSecretCredentials` retire les champs non secrets (ex. `feed_urls` RSS → Settings).

### Limites de sécurité (`httpclient.go`, `errors.go`)

`ValidateConnectorBaseURL` ; `NewConnectorHTTPClient` avec SSRF sur redirections et dial (`internal/utils/security.go`). Erreurs sentinelles + `PartialFetchError` pour échecs partiels.

### Abstraction `Connector`

Interface dans `internal/datasource/connector.go` : `Type`, `Validate`, `ListResources`, `ResolveResourceAncestors`, `FetchAll`, `FetchIncremental`.

**`StreamingConnector`** : `Emit` + `Checkpoint` (snapshot complet). Timeout 2 h, reprise au checkpoint. GitLab, Confluence en streaming ; Seafile, Confluence aussi `FullStreamingConnector`.

**Registre** (`initConnectorRegistry` dans `container.go`) : `notion`, `confluence`, `rss`, `gitlab`, `seafile`, `onedrive`, `google_drive`, `web_crawler`. Entrées metadata non implémentées (GitHub, etc.) → `ErrConnectorNotFound`.

### Modèles (`internal/types/datasource.go`)

| Structure | Description |
| --- | --- |
| `DataSource` | Entité `data_sources` : `Type`, `Config` (JSONB chiffré), `SyncSchedule`, `SyncMode`, `Status`, `SyncDeletions`, `LastSyncCursor`, etc. |
| `SyncLog` | Exécution `sync_logs` : `running`/`success`/`partial`/`failed`/`canceled`, compteurs Created/Updated/… |
| `DataSourceConfig` | `Credentials`, `ResourceIDs`, `Settings` |
| `Resource` / `FetchedItem` / `SyncCursor` / `SyncResult` / `SyncItemError` / `DataSourceSyncPayload` | Comme en référence API |

## Références

- Guide connecteurs : `internal/datasource/CONNECTOR_IMPLEMENTATION_GUIDE.md`
- Module : `internal/datasource/README.md`

## Implémentation

- Framework : `internal/datasource/` (`connector.go`, `scheduler.go`, `httpclient.go`, `errors.go`, `connector/…`)
- HTTP : `internal/handler/datasource.go`, `datasource_credentials.go`
- Service : `internal/application/service/datasource_service.go`
- Types : `internal/types/datasource.go`
