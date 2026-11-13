/** Sources, canaux et fournisseurs de modèles affichés dans « Intégrations ». */
export type Integration = { name: string; logo?: string; icon?: string };

export const dataSources: Integration[] = [
  { name: 'PDF / Office', icon: 'file' },
  { name: 'Pages web', icon: 'external' },
  { name: 'Confluence', logo: 'confluence.svg' },
  { name: 'GitLab', logo: 'gitlab.png' },
  { name: 'Notion', logo: 'notion.ico' },
  { name: 'RSS', logo: 'rss.svg' },
  { name: 'Seafile', logo: 'seafile.png' },
]

export const clients: Integration[] = [
  { name: 'Bulle du site', icon: 'channels' },
  { name: 'Slack', logo: 'slack.svg' },
  { name: 'Telegram', logo: 'telegram.svg' },
  { name: 'MCP Server', logo: 'mcp.svg' },
  { name: 'API', icon: 'code' },
]

export const modelProviders: Integration[] = [
  { name: 'OpenAI', logo: 'openai.svg' },
  { name: 'Claude', logo: 'anthropic.svg' },
  { name: 'Gemini', logo: 'gemini-color.svg' },
  { name: 'Mistral', icon: 'model' },
  { name: 'OpenRouter', icon: 'swap' },
  { name: 'Ollama', logo: 'ollama.svg' },
  { name: 'LiteLLM', logo: 'litellm.ico' },
]
