# Landing GsKnora (Vue 3 + Vite + shadcn-vue)

Page d’accueil produit de GsKnora : présentation, bénéfices pour l’entreprise, fonctions, expérience, pilotage, intégrations et démarrage. Même pile que l’app : Vue 3, Tailwind v4, composants shadcn-vue (`src/components/ui/`), icônes Lucide (`@lucide/vue`), couleurs par jetons (`../shared/brand.css`).

- `src/App.vue` : ordre des sections (`src/components/sections/`).
- Vitrine Global-IT-SS (9 pôles) : `CompanyHero`, `PolesSection`, `EngineIntro`, `TrustSection`, `BookingSection`, `ContactSection` et `src/data/company.ts` restent dans le dossier, non affichés, pour être reportés dans le dépôt du site Global-IT-SS.
- `src/data/` : textes, liens vers la doc, captures et intégrations.
- `src/pages/ModelsPage.vue` : page Benchmarks, servie à `/docs/models/`.
- `public/docs/_home/` : images. Le routeur amont ne transmet que `/` et `/docs/`, donc les fichiers construits sont aussi sous `/docs/_home/`.
- Pré-rendu : `npm run build` produit le HTML complet de chaque page (`scripts/prerender.mjs`) pour le référencement, puis Vue hydrate la page.
- Variables : `NEXT_PUBLIC_APP_URL` et `NEXT_PUBLIC_API_URL` (noms gardés de l’ancienne landing Next.js, pour ne rien changer au `.env` du VPS ni à docker-compose).

Depuis `website-docs/` : `npm run dev` (landing + doc sur http://127.0.0.1:3000), `npm run build` puis `npm run preview` (site statique unifié `static-site/`).
