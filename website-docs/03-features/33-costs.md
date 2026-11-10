# Coûts et usage

Le tableau de bord des coûts montre ce que consomme l'espace : jetons, coûts estimés et temps de réponse, par jour, par modèle, par agent et par canal.

Page : **Pilotage → Coûts et usage** dans le menu principal, réservée aux administrateurs de l’espace. Les prix se saisissent dans **Paramètres → Prix des modèles**.

## Ce qui est compté

Chaque réponse d'un assistant enregistre déjà les jetons que le fournisseur a facturés (entrée et sortie) et le délai avant la réponse. Le tableau de bord additionne ces réponses sur 7, 30 ou 90 jours :

- **Coût estimé** : jetons × prix de la grille ci-dessous.
- **Jetons** : total, avec la part en entrée (question, documents retrouvés, historique) et en sortie (réponse).
- **Réponses** : nombre de réponses, et jetons par réponse en moyenne.
- **Délai moyen avant réponse**, et le délai sous lequel se trouvent 95 % des réponses.

Le graphique montre le coût par jour (ou les jetons tant qu'aucun prix n'est saisi). Les tableaux détaillent par modèle, par agent et par canal : application, bulle de chat du site, messageries, API, automatisations et évaluations.

Les conversations supprimées restent comptées, car leurs jetons ont bien été consommés. Quand un fournisseur ne transmet pas le décompte des jetons, la réponse est comptée sans jetons et le tableau de bord le signale.

## Prix des modèles

GsKnora ne connaît pas vos tarifs. Dans **Paramètres → Prix des modèles**, saisissez pour chaque modèle de chat le prix par million de jetons en entrée et en sortie, tel que l'indique votre fournisseur (sur OpenRouter, la page de chaque modèle l'affiche), et choisissez la devise. Les modèles utilisés sur la période sont signalés, et un bandeau liste ceux qui n'ont pas encore de prix.

Les prix servent seulement à estimer : rien n'est bloqué ni plafonné. Les jetons lus en cache, souvent moins chers, sont comptés au prix normal : l'estimation est donc légèrement haute.

## API

- `GET /api/v1/usage-dashboard?days=30&tz=Europe/Paris` : le tableau de bord (administrateur, ou clé API avec la capacité de gestion des réglages de l'espace).
- `GET` / `PUT /api/v1/tenants/kv/cost-config` : la grille de prix, `{"currency": "EUR", "prices": {"<id du modèle>": {"input_per_million": 0.4, "output_per_million": 1.6}}}`.
