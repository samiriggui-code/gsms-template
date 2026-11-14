import type { Component } from 'vue'
import {
  ArrowRight, Bot, ChartLine, Cloud, Code, Cpu, ExternalLink, FileText, GraduationCap, HardDrive, History,
  House, Layers, MessagesSquare, Mic, Network, Palette, Repeat, Search, Server, ShieldCheck, Sparkles, Wrench,
} from '@lucide/vue'

/** Noms d'icônes des données de la landing → icônes Lucide. */
const icons: Record<string, Component> = {
  arrow: ArrowRight, external: ExternalLink, search: Search, agent: Bot, history: History, sources: Layers,
  channels: MessagesSquare, server: Server, model: Cpu, shield: ShieldCheck, trace: ChartLine, file: FileText,
  code: Code, swap: Repeat, mic: Mic, palette: Palette, cloud: Cloud,
}

/** Une icône par pôle (slug de data/company.ts). */
export const poleIcons: Record<string, Component> = {
  infogerance: HardDrive, reseau: Network, cybersecurite: ShieldCheck, cloud: Cloud, developpement: Code,
  ia: Sparkles, domotique: House, depannage: Wrench, formation: GraduationCap,
}

export function iconFor(name: string): Component {
  return icons[name] ?? Sparkles
}
