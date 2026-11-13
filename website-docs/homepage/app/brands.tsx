import Image from "next/image";
import { iconFor } from "@/components/site/icons";
import { homeAssets } from "../../shared/header";

type Integration = { name: string; logo: string } | { name: string; icon: string };

export const dataSources: Integration[] = [
  { name: "PDF / Office", icon: "file" },
  { name: "Pages web", icon: "external" },
  { name: "Confluence", logo: "confluence.svg" },
  { name: "GitLab", logo: "gitlab.png" },
  { name: "Notion", logo: "notion.ico" },
  { name: "RSS", logo: "rss.svg" },
  { name: "Seafile", logo: "seafile.png" },
];

export const clients: Integration[] = [
  { name: "Bulle du site", icon: "channels" },
  { name: "Slack", logo: "slack.svg" },
  { name: "Telegram", logo: "telegram.svg" },
  { name: "MCP Server", logo: "mcp.svg" },
  { name: "API", icon: "code" },
];

export const modelProviders: Integration[] = [
  { name: "OpenAI", logo: "openai.svg" },
  { name: "Claude", logo: "anthropic.svg" },
  { name: "Gemini", logo: "gemini-color.svg" },
  { name: "Mistral", icon: "model" },
  { name: "OpenRouter", icon: "swap" },
  { name: "Ollama", logo: "ollama.svg" },
  { name: "LiteLLM", logo: "litellm.ico" },
];

export function IntegrationMark({ item }: { item: Integration }) {
  return <>
    {"logo" in item
      ? <Image src={`${homeAssets}/brands/${item.logo}`} alt="" aria-hidden="true" width={22} height={22} />
      : (() => { const ItemIcon = iconFor(item.icon); return <ItemIcon aria-hidden="true" />; })()}
    {item.name}
  </>;
}
