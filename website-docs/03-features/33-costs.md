# Coûts et usage

Le tableau de bord des coûts montre ce que consomme l'espace : jetons, coûts estimés et temps de réponse, par jour, par modèle, par agent et par canal.

Page : **Pilotage → Coûts et usage** dans le menu principal, réservée aux administrateurs de l’espace. Les prix se saisissent dans **Paramètres → Prix des modèles**.

<Screenshot
  src="/screenshots/pilotage-costs.png"
  caption="Pilotage → Coûts et usage : coût estimé, jetons, réponses, délai, coût par jour, par modèle, par agent et par canal"
  hint="Période de 30 jours, plafond mensuel affiché sous les totaux." />

<Screenshot
  src="/screenshots/settings-costs.png"
  caption="Paramètres → Prix des modèles : prix par million de jetons et plafond mensuel"
  hint="Devise, prix d’entrée et de sortie, plafond et action quand il est dépassé." />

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

Les prix servent à estimer. Les jetons lus en cache, souvent moins chers, sont comptés au prix normal : l'estimation est donc légèrement haute.

## Plafond mensuel

Sur la même page, **Plafond mensuel** fixe ce que l'espace veut dépenser au plus par mois, dans la devise choisie. La dépense est estimée avec les prix ci-dessus, du 1er du mois (heure du serveur) jusqu'à maintenant ; les modèles sans prix ne comptent pas. Vide ou 0 : pas de plafond.

Deux actions possibles une fois le plafond atteint :

- **Journaliser seulement** (par défaut) : les questions continuent. Le dépassement est inscrit une fois par mois au journal d'audit (action `cost.budget_exceeded`).
- **Refuser les nouvelles questions** : chaque nouvelle question reçoit un message qui indique que le budget du mois est atteint, sans appel au modèle, jusqu'au mois suivant ou jusqu'à ce que l'administrateur relève le plafond.

La dépense du mois est recalculée au plus une fois par minute : une question peut donc passer juste après le dépassement. Le tableau des coûts affiche une barre « Ce mois-ci : … sur … ».

## API

- `GET /api/v1/usage-dashboard?days=30&tz=Europe/Paris` : le tableau de bord (administrateur, ou clé API avec la capacité de gestion des réglages de l'espace).
- `GET` / `PUT /api/v1/tenants/kv/cost-config` : la grille de prix et le plafond, `{"currency": "EUR", "prices": {"<id du modèle>": {"input_per_million": 0.4, "output_per_million": 1.6}}, "monthly_budget": 50, "budget_action": "log"}` (`budget_action` : `log` ou `block`).
