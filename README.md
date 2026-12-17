# GsKnora

**GsKnora** — plateforme de connaissances et d’agents IA de **Global-IT-SS**.  
Le modèle commun de ses applications.

*GsKnora is Global-IT-SS’s knowledge and AI agent platform — the shared template for its apps.*

<p align="center">
  <img src="./docs/images/gsknora/gs-knowledge-bases.png" alt="GsKnora — bases de connaissances de l’espace de travail" width="100%">
  <br>
  <em>Bases de connaissances, agents, automatisations et pilotage — interface en français.</em>
</p>

<p align="center">
  <a href="https://app.global-it-ss.com"><img alt="App" src="https://img.shields.io/badge/app-app.global--it--ss.com-1a5f4a?style=flat-square&labelColor=0f172a"></a>
  <a href="./website-docs/01-getting-started/03-quickstart.md"><img alt="Docs" src="https://img.shields.io/badge/docs-démarrage%20rapide-1a5f4a?style=flat-square&labelColor=0f172a"></a>
  <a href="./CHANGELOG.md"><img alt="Release" src="https://img.shields.io/badge/release-v0.9.0-1a5f4a?style=flat-square&labelColor=0f172a"></a>
  <a href="./LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-1a5f4a?style=flat-square&labelColor=0f172a"></a>
</p>

<p align="center">
  <b>Français</b> · <a href="./website-docs/en/01-getting-started/07-licences-credits.md">English (licences)</a>
</p>

> **Origine.** GsKnora est basé sur [WeKnora](https://github.com/Tencent/WeKnora) (Tencent), MIT — [licences et crédits](./website-docs/01-getting-started/07-licences-credits.md). WeKnora n’est **pas** la marque de ce produit. README amont archivé : [`docs/upstream/WEKNORA-README.en.md`](./docs/upstream/WEKNORA-README.en.md).  
> Après `git clone`, lancez `./scripts/clone-research.sh` si vous avez besoin de la veille sous `research/` ([README-GLOBAL-IT-SS.md](./README-GLOBAL-IT-SS.md)).

<p align="center">
  <a href="#overview">Overview</a> ·
  <a href="#captures">Captures</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#features">Features</a> ·
  <a href="#documentation">Docs</a>
</p>

## Overview

GsKnora réunit les documents d’une équipe pour les **chercher**, les **raisonner** et les **faire travailler** avec des agents.

Trois modes sur les **mêmes** bases de connaissances :

| | |
|---|---|
| **RAG** | Réponses vérifiables, recherche hybride, citations |
| **Agent** | Tâches multi-étapes, skills, sandbox, MCP, navigateur, mémoire |
| **Wiki** | Savoir organisé, graphe, historique / rollback |

Au-delà :

- **Mémoire** longue durée (profil, préférences, faits confirmés) et curation des chunks  
- **Sources** : Confluence, GitLab, Notion, Seafile, RSS… + 10+ formats (PDF, Word, images, Excel…)  
- **Canaux** : chat web, Slack / Telegram / WhatsApp, widget embed, MCP Server, CLI `gsknora`  
- **Modèles** : OpenAI, Anthropic, Gemini, OpenRouter, Ollama, LiteLLM…  
- **Pilotage** : RBAC multi-espace, garde-fous, évaluations, coûts, Langfuse  
- **Déploiement** : chez vous (Docker / VPS) — vos données restent sous votre contrôle  

## Captures

<p align="center">
  <img src="./docs/images/gsknora/gs-agents.png" alt="GsKnora — agents" width="100%">
  <br><em>Agents</em>
</p>

<p align="center">
  <img src="./docs/images/gsknora/gs-automations.png" alt="GsKnora — automatisations" width="100%">
  <br><em>Automatisations</em>
</p>

<table>
  <tr>
    <td width="50%" valign="top">
      <img src="./docs/images/gsknora/gs-guardrails.png" alt="GsKnora — garde-fous" width="100%">
      <br><sub>Garde-fous</sub>
    </td>
    <td width="50%" valign="top">
      <img src="./docs/images/gsknora/gs-pilotage-evaluations.png" alt="GsKnora — évaluations" width="100%">
      <br><sub>Pilotage · évaluations</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <img src="./docs/images/gsknora/gs-pilotage-costs.png" alt="GsKnora — coûts" width="100%">
      <br><sub>Pilotage · coûts</sub>
    </td>
    <td width="50%" valign="top">
      <img src="./docs/images/gsknora/gs-knowledge-bases.png" alt="GsKnora — bases" width="100%">
      <br><sub>Bases de connaissances</sub>
    </td>
  </tr>
</table>

## Quick Start

| | | |
|---|---|---|
| **App** | Espace pro hébergé | [app.global-it-ss.com](https://app.global-it-ss.com) |
| **Doc** | Installation & démarrage | [website-docs/…](./website-docs/01-getting-started/02-installation.md) |
| **Self-hosted** | Docker Compose | ci-dessous |

### Docker Compose

```bash
git clone https://github.com/samiriggui-code/gsms-template.git
cd gsms-template
cp .env.example .env    # éditer modèles, secrets, ports
docker compose pull
docker compose up -d
```

Ouvrez l’UI (port selon `.env` / compose) et suivez l’onboarding.  
Guide détaillé : [Installation](./website-docs/01-getting-started/02-installation.md) · [Démarrage rapide](./website-docs/01-getting-started/03-quickstart.md).

**Dev local (extrait)** — ParadeDB + Redis puis backend / frontend : voir [HANDOFF.md](./HANDOFF.md) et [README-GLOBAL-IT-SS.md](./README-GLOBAL-IT-SS.md).

```bash
docker compose --env-file .env -f docker-compose.dev.yml up -d postgres redis
# frontend
cd frontend && npm ci && npm run dev
```

## Features

| Domaine | Contenu |
|---|---|
| [Chat & agent](./website-docs/03-features/) | Q&A RAG, agent ReAct, steer / fork, mémoire, assistant GsKnora |
| [Connaissances](./website-docs/03-features/02-knowledge-base.md) | Bases, parsing, galerie, wiki, graphe |
| [Skills & sandbox](./website-docs/03-features/) | Skills, terminal, desktop, MCP |
| [Réunions](./website-docs/03-features/29-meetings.md) | Teams / Zoom / Google Meet |
| [Voix](./website-docs/03-features/30-voice.md) | TTS / dictée (ElevenLabs…) |
| [Pilotage](./website-docs/landing/) | Garde-fous, évaluations, coûts |
| [Clients](./website-docs/05-clients/) | Web, CLI `gsknora`, SDK, desktop, embed |

## Documentation

| | |
|---|---|
| Licences & crédits | [07-licences-credits.md](./website-docs/01-getting-started/07-licences-credits.md) |
| Architecture | [website-docs/02-architecture/](./website-docs/02-architecture/) |
| API | [website-docs/04-api/](./website-docs/04-api/) |
| Audit WeKnora × Agent Memory | [docs/gsms-audit/](./docs/gsms-audit/) |
| Handoff / règles agents | [HANDOFF.md](./HANDOFF.md) · [GSMS.md](./GSMS.md) · [CLAUDE.md](./CLAUDE.md) |

Site landing + doc unifiés : `cd website-docs && npm run setup && npm run build`.

## Variante FounderShell

Remodelage **React + Shell FounderOS** (desktop Electron) autour de ce socle :  
[`Gsms-gsknora-foundershell`](https://github.com/samiriggui-code/Gsms-gsknora-foundershell).

---

`README_CN.md` / `README_JA.md` / `README_KO.md` = documentation amont WeKnora (sync). La marque produit de **ce** dépôt est **GsKnora**.
