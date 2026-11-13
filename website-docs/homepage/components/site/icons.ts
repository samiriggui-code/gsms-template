import {
  ArrowRight, Bot, BookOpen, Brain, Building2, ChartLine, Cloud, Code, Cpu, ExternalLink, FileText, Globe,
  GraduationCap, HardDrive, History, Home, Layers, LifeBuoy, Lock, MessagesSquare, Network, Plug, Repeat,
  Search, Server, ShieldCheck, Sparkles, Wrench, Zap, type LucideIcon,
} from "lucide-react";

/** Noms d'icônes utilisés dans les données de la landing → icônes Lucide. */
export const icons: Record<string, LucideIcon> = {
  arrow: ArrowRight, external: ExternalLink, search: Search, agent: Bot, history: History, sources: Layers,
  channels: MessagesSquare, server: Server, model: Cpu, shield: ShieldCheck, trace: ChartLine, file: FileText,
  code: Code, swap: Repeat, plug: Plug, docs: BookOpen, sparkles: Sparkles, zap: Zap, lock: Lock, globe: Globe,
  brain: Brain,
};

/** Une icône par pôle (slug de company/data.ts). */
export const poleIcons: Record<string, LucideIcon> = {
  infogerance: HardDrive, reseau: Network, cybersecurite: ShieldCheck, cloud: Cloud, developpement: Code,
  ia: Sparkles, domotique: Home, depannage: Wrench, formation: GraduationCap,
};

export { Building2, LifeBuoy };

export function iconFor(name: string): LucideIcon {
  return icons[name] ?? Sparkles;
}
