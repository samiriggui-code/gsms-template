# Interface, thèmes et personnalisation

L’interface de GsKnora est construite avec des composants shadcn-vue (Tailwind CSS, icônes Lucide). Elle est sobre et rapide : menu à gauche, conversation au centre, réponses en police serif sur une colonne lisible, fenêtres qui s’ouvrent en douceur. Elle fonctionne de la même façon sur ordinateur, tablette et iPhone.

Toutes les couleurs passent par des jetons de thème. C’est ce qui permet à chaque espace de choisir son thème en un clic, sans que rien ne reste « codé en dur ».

<Screenshot
  src="/screenshots/chat-home.png"
  caption="Accueil du chat : menu et conversations récentes à gauche, zone de saisie au centre"
  hint="Thème Claude, mode clair." />

## Thème de couleurs de l’espace {#theme-espace}

Un administrateur de l’espace choisit le thème dans **Paramètres → Paramètres généraux → Thème de couleurs de l’espace**. Le thème règle les couleurs, les arrondis, les ombres et la police de toute l’interface. Il s’applique à tous les membres de l’espace et à la bulle de discussion intégrée au site. Les autres membres voient le sélecteur sans pouvoir le changer.

<Screenshot
  src="/screenshots/settings-general.png"
  caption="Paramètres généraux : langue, mode clair ou sombre, et thème de couleurs de l’espace"
  hint="Huit modèles, bouton « Importer un thème »." />

Huit modèles sont fournis : **Claude** (crème et terre cuite, le thème par défaut), **GsKnora**, **Modern Minimal**, **Vercel**, **Ocean Breeze**, **Nature**, **Amethyst Haze** et **Caffeine**. Un clic sur une carte applique le thème à tout l’espace ; un message confirme l’enregistrement.

<Screenshot
  src="/screenshots/theme-nature.png"
  caption="Le même écran avec le thème Nature : menu, boutons et logo suivent la couleur du thème"
  hint="Liste des bases de connaissances." />

<Screenshot
  src="/screenshots/theme-ocean-dark.png"
  caption="Thème Ocean Breeze en mode sombre"
  hint="Accueil du chat." />

### Importer un thème

Le bouton **Importer un thème** accepte un thème créé sur [tweakcn.com](https://tweakcn.com) : ouvrez « Code », copiez le CSS (ou le JSON du registre) et collez-le. Il faut au moins `--background` et `--primary` dans `:root`. Un aperçu s’affiche avant d’appliquer le thème à l’espace.

### Le demander à l’Assistant

L’[Assistant GsKnora](26-weknora-assistant.md) sait lire et changer le thème de l’espace : « mets le thème Nature », « quel est le thème actuel ? ». Il agit avec vos droits : seul un administrateur peut changer le thème.

### Clair ou sombre : un choix personnel

Le mode **clair**, **sombre** ou **suivre le système** reste propre à chaque personne, dans les Paramètres généraux ou d’un clic sur le soleil ou la lune en bas de la barre latérale. Le thème de l’espace a une variante claire et une variante sombre.

<Screenshot
  src="/screenshots/chat-dark.png"
  caption="Une conversation en mode sombre"
  hint="Thème Claude." />

## Bas de la barre latérale {#barre-laterale}

À côté de votre nom, en bas de la barre latérale :

| Élément | Rôle |
| --- | --- |
| **Votre nom** | Ouvre le menu du compte : changer d’espace de travail, paramètres personnels, paramètres de l’espace, membres, gestion des modèles, tous les paramètres, administration système (administrateurs de la plateforme), aide et documentation, déconnexion |
| **Soleil / lune** | Passe du mode clair au mode sombre |
| **Drapeau** | Change la langue de l’interface (français ou anglais) |
| **Cloche** | Ouvre les notifications : résultat des automatisations et validations qu’elles attendent |

<Screenshot
  src="/screenshots/user-menu.png"
  caption="Menu du compte ouvert depuis le bas de la barre latérale"
  hint="Espace de travail, paramètres, aide et déconnexion." />

<Screenshot
  src="/screenshots/notifications.png"
  caption="Panneau des notifications, ouvert depuis la cloche"
  hint="Sur téléphone, il s’ouvre au-dessus de la cloche." />

## Profil utilisateur {#profil}

**Paramètres → Profil utilisateur** montre votre nom, votre e-mail, votre rôle dans l’espace et votre mode de connexion. On y règle :

- la **photo de profil** : une image chargée (PNG, JPG ou WebP, recadrée en carré dans le navigateur) ou un avatar choisi dans la galerie ;
- les **informations personnelles**, visibles par les membres de vos espaces : nom complet, poste, service, téléphone et quelques mots « À propos ».

<Screenshot
  src="/screenshots/user-profile.png"
  caption="Profil utilisateur : photo, informations personnelles et sécurité du compte"
  hint="Paramètres → Profil utilisateur." />

## Sur iPhone et Android {#mobile}

Sur un téléphone, le menu se replie derrière le bouton en haut à gauche, la zone de saisie reste collée en bas de l’écran et les fenêtres s’ouvrent comme des feuilles qui montent du bas. Les listes passent en cartes empilées.

<Screenshot
  src="/screenshots/chat-iphone.png"
  caption="Une conversation sur iPhone"
  hint="390 px de large." />

<Screenshot
  src="/screenshots/kb-list-iphone.png"
  caption="Bases de connaissances sur iPhone"
  hint="Cartes empilées, tri et recherche." />

## Après une mise à jour {#mise-a-jour}

Quand une nouvelle version est déployée, les fichiers de l’application changent de nom. Un onglet resté ouvert depuis l’ancienne version se recharge alors tout seul, une fois, à la page demandée, au lieu d’afficher une page sans mise en forme. Un garde de 30 secondes évite toute boucle de rechargement.

Si le navigateur est trop ancien, ou si un réseau d’entreprise bloque les feuilles de style, la page d’accueil affiche un message clair qui explique quoi faire, au lieu d’une page vide.

## API

| Méthode | Chemin | Rôle |
| --- | --- | --- |
| `GET` | `/api/v1/tenants/current/ui-theme` | Thème de l’espace courant (`preset_id`, et `custom` pour un thème importé) ; sans choix, le thème `claude` |
| `PUT` | `/api/v1/tenants/current/ui-theme` | Change le thème de l’espace (administrateurs). Corps : `{"preset_id": "nature"}`, ou `{"preset_id": "custom", "custom": {…}}` |

Les identifiants des modèles sont `claude`, `gsknora`, `modern-minimal`, `vercel`, `ocean-breeze`, `nature`, `amethyst-haze` et `caffeine`.

## Pour les développeurs

Les règles du front (composants shadcn-vue, jetons de thème, pas de couleur en dur, plus aucun composant TDesign) sont dans `docs/frontend-shadcn-vue.md` du dépôt. Les modèles de thème sont dans `frontend/src/theme/presets.ts`, synchronisés avec `internal/types/ui_theme.go`.
