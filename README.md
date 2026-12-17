# GsKnora

**GsKnora** est la plateforme de connaissances et d’agents IA éditée par **Global-IT-SS**, et le modèle commun de ses applications.

*GsKnora is the knowledge and AI agent platform published by Global-IT-SS, and the common template for its applications.*

| | |
|---|---|
| Marque produit | **GsKnora** |
| Dépôt template | [`samiriggui-code/gsms-template`](https://github.com/samiriggui-code/gsms-template) |
| Site / doc | `website-docs/` (landing Global-IT-SS + documentation) |
| Licences | [Licences et crédits](./website-docs/01-getting-started/07-licences-credits.md) |

> **Origine du code.** GsKnora est basé sur [WeKnora](https://github.com/Tencent/WeKnora) (Tencent), sous licence MIT ([LICENSE](./LICENSE), conservé sans modification). WeKnora et Tencent sont des marques de leurs propriétaires, citées uniquement pour indiquer l’origine du code ; **GsKnora n’est pas un produit de Tencent**.  
> L’ancien README amont (anglais WeKnora) est archivé dans [`docs/upstream/WEKNORA-README.en.md`](./docs/upstream/WEKNORA-README.en.md).  
> Les noms **techniques** (`weknora` CLI legacy, `WEKNORA_*`, `X-WeKnora-Signature`, images Docker historiques) peuvent rester pour compatibilité — voir la page licences.

---

## Ce que GsKnora fait

- **RAG** : bases de connaissances, parsing multi-format, recherche hybride, citations  
- **Agents** : raisonnement multi-étapes, skills, sandbox, MCP, mémoire  
- **Wiki / organisation** du savoir d’équipe  
- **Canaux** : chat web, intégrations IM, widget embed, CLI (`gsknora`)  
- **Multi-espace** : tenants, rôles, clés API, audit  

Déploiement : Docker Compose / VPS (voir `docs/deploy-vps.md`, `website-docs/`).

---

## Démarrage rapide

```bash
git clone https://github.com/samiriggui-code/gsms-template.git
cd gsms-template
./scripts/clone-research.sh   # veille Tencent (optionnel, non versionnée)
cp .env.example .env          # puis éditer
docker compose pull
docker compose up -d
```

- App / API : suivre [Installation](./website-docs/01-getting-started/02-installation.md) et [Démarrage rapide](./website-docs/01-getting-started/03-quickstart.md)  
- Frontend legacy Vue : `cd frontend && npm ci && npm run dev`  
- Site landing + doc : `cd website-docs && npm run setup && npm run build`  

Guide Global-IT-SS après clone : [README-GLOBAL-IT-SS.md](./README-GLOBAL-IT-SS.md)  
État chantier / règles : [HANDOFF.md](./HANDOFF.md) · [GSMS.md](./GSMS.md) · [CLAUDE.md](./CLAUDE.md)

---

## Documentation

| Sujet | Lien |
|---|---|
| Licences et crédits | [website-docs/…/07-licences-credits.md](./website-docs/01-getting-started/07-licences-credits.md) |
| Installation | [02-installation.md](./website-docs/01-getting-started/02-installation.md) |
| Fonctionnalités | [website-docs/03-features/](./website-docs/03-features/) |
| Audit WeKnora × Agent Memory | [docs/gsms-audit/](./docs/gsms-audit/) |
| README WeKnora amont (archive) | [docs/upstream/WEKNORA-README.en.md](./docs/upstream/WEKNORA-README.en.md) |

Les fichiers `README_CN.md` / `README_JA.md` / `README_KO.md` sont des copies amont WeKnora (référence sync) ; la marque produit de ce dépôt est **GsKnora**.

---

## Variante FounderShell

Le remodelage **React + Shell FounderOS** autour de ce socle vit dans  
[`samiriggui-code/Gsms-gsknora-foundershell`](https://github.com/samiriggui-code/Gsms-gsknora-foundershell)  
(`FOUNDERSHELL.md`, `docs/foundershell/`).
