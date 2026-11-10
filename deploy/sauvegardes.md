# Sauvegardes des données des clients

Le code vit dans git. Les données des clients n'y sont pas : bases de connaissances, documents, agents,
conversations, comptes, et données propres à chaque appli bâtie sur le socle. Elles sont sur le serveur, dans la base Postgres
et dans les volumes Docker. Ces scripts en font des copies et savent les remettre en place.

Ce mécanisme fait partie du socle commun (gsms-template) : il marche pareil pour toutes les applis bâties dessus.
Une appli ajoute ses propres raisons de sauvegarder dans `scripts/sauvegarde-declencheurs/`, sans toucher au
reste.

## Quand une sauvegarde est faite

| Type | Quand | Gardées par défaut |
|---|---|---|
| `avant-mise-a-jour` | à chaque déploiement (`deploy-vps.sh` → `deploy-global-it-ss.sh`), juste avant le redémarrage | 10 |
| `hebdo` | chaque semaine, la nuit du jour choisi (dimanche par défaut) | 8 |
| `manuelle` | `./scripts/sauvegarde.sh` | 10 |
| `avant-restauration` | au début de chaque restauration, pour pouvoir revenir en arrière | 5 |

Si la sauvegarde d'avant mise à jour échoue, le déploiement s'arrête et l'appli en place continue de tourner.
`--sans-sauvegarde` permet de passer outre, en cas d'urgence seulement.

La sauvegarde de nuit est programmée par `deploy-global-it-ss.sh` (via `installer-sauvegardes.sh`) dans la
crontab du serveur, à 02:30 par défaut. Une même nuit ne fait qu'une copie, même si plusieurs raisons tombent
ensemble.

## Ce que contient une sauvegarde

Un dossier `<date>_<type>` dans `/opt/global-it-ss-sauvegardes` (à côté du dépôt, jamais dedans), réservé à
l'utilisateur du serveur :

- `base.dump` : toute la base Postgres (`pg_dump`, relu après écriture pour vérifier qu'il se restaure) ;
- `roles.sql` : les comptes Postgres ;
- `volumes/*.tar.gz` : fichiers déposés (`data-files`) et, s'ils existent, stockage objet et bases de vecteurs ;
- `env.sauvegarde` : copie du `.env` de l'époque ;
- `MANIFESTE` (date, type, commit déployé, volumes) et `SHA256SUMS` (empreintes de chaque fichier).

Une sauvegarde est écrite dans un dossier caché puis renommée à la fin : un dossier visible est toujours complet.
Avant de commencer, le script vérifie qu'il reste assez de place sur le disque.

## Commandes, sur le serveur

```bash
cd /opt/global-it-ss
./scripts/sauvegarde.sh                  # sauvegarde manuelle
./scripts/sauvegarde.sh --liste          # sauvegardes présentes
./scripts/restaurer-sauvegarde.sh <nom>  # remet les données dans l'état de cette sauvegarde
tail -50 /opt/global-it-ss-sauvegardes/journal.log   # journal des sauvegardes de nuit
```

La restauration vérifie les empreintes, fait d'abord une sauvegarde `avant-restauration` de l'état actuel,
arrête l'appli, recrée la base, remet les volumes à l'identique et redémarre. Elle demande de taper
`RESTAURER`. Elle ne remplace jamais le `.env`.

## Réglages (dans le `.env` du serveur, tous facultatifs)

`SAUVEGARDE_DIR`, `SAUVEGARDE_HEURE` (HH:MM), `SAUVEGARDE_JOUR_HEBDO` (1 = lundi … 7 = dimanche),
`SAUVEGARDE_GARDER_<TYPE>` (ex. `SAUVEGARDE_GARDER_HEBDO=8`), `SAUVEGARDE_ESPACE_MIN_MO`. Voir `.env.example`.

## Ajouter une raison de sauvegarder (pour une appli)

Un fichier `scripts/sauvegarde-declencheurs/<appli>.<type>.sql` : une requête qui rend un nombre. Chaque nuit,
si ce nombre est plus grand que 0, une sauvegarde du type `<type>` est faite. La requête reçoit `:'depuis'`,
la date du passage précédent. Exemple : `monappli.fin-de-dossier.sql` (le socle n'en fournit aucun). La requête doit rendre 0 tant que
les tables de l'appli n'existent pas.

## Copie hors du serveur

Ces copies sont sur le disque du VPS : seules, elles protègent d'une mauvaise mise à jour, d'une suppression ou
d'une erreur de manipulation, pas de la perte du serveur. Les sauvegardes du VPS chez Hostinger (panneau du VPS,
« Backups & Monitoring ») copient tout le disque, dossier `/opt/global-it-ss-sauvegardes` compris, et sont
stockées hors du serveur : chaque semaine par défaut, chaque jour avec l'option des sauvegardes quotidiennes
(recommandée). Elles ne gardent que quelques dates et restaurent tout le VPS d'un bloc ; les sauvegardes de ces
scripts restaurent une seule appli, à la date voulue.
