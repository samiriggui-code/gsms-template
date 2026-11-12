# Site web (sitemap)

`web_crawler` synchronise vers la base de connaissances les pages publiques d’un ou plusieurs sites web, à partir de leur sitemap, avec planification, incrémental, reprise et rapprochement des suppressions. Flux général : [Synchronisation des sources de données](10-datasource.md).

Aucun compte ni clé n’est nécessaire : seules les pages publiques sont lues.

## Configuration dans la base de connaissances

1. Paramètres de la base → **Sources de données** → **Nouveau**, « Site web (sitemap) ».
2. **Adresses des sites**, une par ligne :
   - la page d’accueil (`https://www.exemple.fr`) : le sitemap est trouvé via `robots.txt`, puis `/sitemap.xml` ou `/sitemap_index.xml` ;
   - une rubrique (`https://www.exemple.fr/docs/`) : seules les pages sous ce chemin sont gardées ;
   - le sitemap lui-même (`https://www.exemple.fr/sitemap-docs.xml`).
3. En option : **chemins à inclure** (`/docs`, `/blog`), **chemins à exclure** (`/panier`, `/compte`), **nombre maximal de pages par site** (1000 par défaut, jusqu’à 10 000). L’exclusion l’emporte sur l’inclusion.
4. Tester la connexion : le test lit `robots.txt` et le premier sitemap de chaque site.
5. Cocher les sites à synchroniser, choisir le mode, la planification et la synchronisation des suppressions, enregistrer, puis lancer une synchronisation manuelle.

## Ce que fait une synchronisation

- Les index de sitemaps (jusqu’à 3 niveaux), les sitemaps compressés (`.xml.gz`) et les sitemaps texte (une URL par ligne) sont lus.
- Seules les pages du même hôte que l’adresse configurée sont lues ; une page qui redirige vers un autre site apparaît en erreur dans l’historique (un passage de `exemple.fr` à `www.exemple.fr` est accepté).
- `robots.txt` est respecté (groupe `GsKnora` s’il existe, sinon `*`), ainsi que `Crawl-delay` jusqu’à 10 s. Sinon, les requêtes sont espacées de 300 ms.
- Les pages HTML sont réduites à leur contenu principal (menus et pieds de page retirés) et enregistrées en Markdown, avec le titre et l’adresse de la page en tête. Les PDF, Word, Excel, PowerPoint, texte et CSV listés dans le sitemap sont importés tels quels. Les images, vidéos et archives sont ignorées.
- Une page dont la date `lastmod` n’a pas changé n’est pas retéléchargée. Une page sans `lastmod` est relue, mais réimportée seulement si son texte a changé.
- Une page retirée du sitemap, ou qui répond 404 ou 410, est retirée de la base si « Synchroniser les suppressions » est actif.
- Si `robots.txt` ou le sitemap principal est injoignable, la synchronisation s’arrête sans rien supprimer. Si un sitemap imbriqué est illisible ou si le nombre maximal de pages est atteint, les pages lues sont mises à jour mais aucune suppression n’est faite.
- Les fichiers sont rangés sous `<hôte>/<chemin>` (`www.exemple.fr/docs/installation.md`).

## Réseau et sécurité

Toutes les requêtes passent par le client protégé contre le SSRF : une adresse ou une redirection vers le réseau interne est refusée. Aucun en-tête d’authentification n’est envoyé. L’agent utilisateur est `GsKnora-WebCrawler/1.0`.

## Référence d’implémentation

Paquet `internal/datasource/connector/webcrawler` : `sitemap.go` (découverte, index, gzip, périmètre), `robots.go` (règles RFC 9309, motifs `*` et `$`), `client.go` (reprises sur 429/5xx et `Retry-After` jusqu’à 30 s), `page.go` (HTML vers Markdown, noms de fichiers, empreintes), `sync.go` (parcours, rapprochement des suppressions), `cursor.go` (empreinte par URL). Identifiants de ressource : adresses des sites.
