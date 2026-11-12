# What's new in GsKnora

GsKnora ships in small steps. This page sums up what each brings; details are on each feature page.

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
