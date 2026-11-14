# What's new in GsKnora

GsKnora ships in small steps. This page sums up what each brings; details are on each feature page.

## November 2026: new interface, themes and voice

<Screenshot
  src="/screenshots/introduction-overview.png"
  caption="GsKnora in November 2026: shadcn-vue interface, Claude theme, an agent answer with its reasoning"
  hint="Default workspace theme." />

- **[New interface](../03-features/36-interface.md)**: every screen rebuilt with shadcn-vue components (Tailwind, Lucide icons): answers without bubbles in a serif font, rounded input card, smooth windows, bottom sheets on phones. TDesign is gone.
- **[Workspace color theme](../03-features/36-interface.md#workspace-theme)**: the administrator picks one of eight themes in one click (Claude by default, GsKnora, Modern Minimal, Vercel, Ocean Breeze, Nature, Amethyst Haze, Caffeine) or imports a tweakcn theme. Screens, logo, icons and the website chat bubble all follow. The Assistant can change it too.
- **[Bottom of the sidebar](../03-features/36-interface.md#sidebar)**: account menu, light/dark button, FR/EN language flag and notification bell.
- **[User profile](../03-features/36-interface.md#profile)**: photo, full name, job title, department, phone and “About”.
- **[Voice conversation](../03-features/30-voice.md#voice-conversation)** with an animated orb in the theme colors (listening, thinking, speaking), and **dictation** with a live waveform.
- **[Clearer answers](../03-features/18-chat-experience.md)**: agent reasoning and searched sources folded above the answer.
- **[On iPhone](../03-features/36-interface.md#mobile)**: input box at the bottom, folded menu, card lists.
- **[Automatic reload after an update](../03-features/36-interface.md#after-update)**: no more unstyled page in a tab left open.
- **No more leftover blue**: icon, logo, website chat bubble and screens follow the workspace theme.
- **[Fallback model](../03-features/06-models.md), monthly spending cap and refused terms in answers**.

## Quality and cost control

- **[Guardrails](../03-features/31-guardrails.md)**: every question and answer, on every channel, is checked (hijack attempts, refused terms, personal data, system prompt leaks). "Log only" by default, with an incident log; "Block" refuses without calling the model.
- **[Evaluations](../03-features/32-test-sets.md)**: reference question sets asked to an agent as in a real chat, scored on sources found, expected answer coverage and an optional AI grade. Runs are kept and compared question by question.
- **[Costs and usage](../03-features/33-costs.md)**: tokens, estimated costs and answer times by day, model, agent and channel, with a price list per model.
- **[Answer feedback](../03-features/35-retours.md)**: thumbs up or down under each answer, with a comment and the right answer; reviewed in Monitoring, then added to the test questions or to a FAQ.

## Documents and search

- Scans read in French by default with [Docling](../03-features/03-document-parsing.md), fast mode available, Mistral OCR optional.
- Parsing engines hosted outside Europe hidden from the interface.

## Assistant, agents and automations

- [GsKnora assistant](../03-features/26-weknora-assistant.md), [agent collaboration](../03-features/26-weknora-assistant.md#multi-agent-collaboration), scheduled [automations](../03-features/27-automations.md) and [execution permissions](../03-features/28-agent-permissions.md).
- Shared [memory](../03-features/23-memory.md) per team and per agent, and projects with an up-to-date sheet.
- [Meetings](../03-features/29-meetings.md) from Teams, Zoom and Google Meet: transcripts imported into the knowledge base.
- [Voice conversation](../03-features/30-voice.md).

## For France

- Interface, assistant, prompts and documentation in French, English second.
- WhatsApp channel; China-only messaging, sources and vendors hidden by default.
- Featured vendors: local Ollama, Anthropic (Claude), Mistral, OpenRouter and ElevenLabs for voice.
