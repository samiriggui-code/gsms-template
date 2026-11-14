// Product navigation and shared masthead icons.
export type SiteNavChild = {
  label: string;
  href: string;
};

export type SiteNavItem = {
  label: string;
  href: string;
  badge?: string;
  external?: boolean;
  children?: SiteNavChild[];
};

export const siteNavigation: SiteNavItem[] = [
  { label: 'Pourquoi GsKnora', href: '/#benefits' },
  { label: 'Fonctions', href: '/#capabilities' },
  { label: 'Expérience', href: '/#experience' },
  { label: 'Pilotage', href: '/#pilotage' },
  { label: 'Intégrations', href: '/#ecosystem' },
  { label: 'Documentation', href: '/docs/' },
  {
    label: 'Benchmarks',
    href: '/docs/models',
    children: [
      { label: 'LLM', href: '/docs/models#llm' },
      { label: 'Embed', href: '/docs/models#embed' },
      { label: 'Rerank', href: '/docs/models#rerank' },
      { label: 'Jeux de données', href: '/docs/models#dataset' },
    ],
  },
];
// The site sits behind an upstream router that forwards only `/` and `/docs/`.
// Everything else the homepage loads (Next chunks, images) is served from here:
// Next's assetPrefix points at it and homepage/public mirrors the same path.
export const homeAssets = '/docs/_home';
/** En-tête doc + homepage (assets sous homepage/public → /docs/_home/). */
export const siteBrand = {
  name: 'GsKnora',
  tagline: 'Plateforme IA',
  logoSrc: `${homeAssets}/brand-gsknora/icon.svg`,
} as const;
/** Symbole GsKnora (provisoire) : carré arrondi aux couleurs du thème (jeton --primary), K de Knora. */
export const brandMark = {
  viewBox: '0 0 24 24',
  path: 'M9 6.5v11M9 12l5.5-5.5M10.8 10.2l3.7 7.3',
} as const;
const configuredAppUrl = typeof process === 'undefined' ? undefined : process.env.NEXT_PUBLIC_APP_URL;
export const proAppUrl = (configuredAppUrl ?? 'https://app.global-it-ss.com').replace(/\/$/, '');
export const headerIcons: Record<string, string> = {
  sun: 'M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5',
  moon: 'M20.8 13A9 9 0 0 1 11 3.2 9 9 0 1 0 20.8 13Z',
  menu: 'M4 6h16M4 12h16M4 18h16',
  close: 'm5 5 14 14M5 19 19 5',
  external: 'M8 5H5v14h14v-3M12 5h7v7M10 14 19 5',
  chevron: 'm6 9 6 6 6-6',
  github: 'M9 19c-4.3 1.3-4.3-2.2-6-2.7m12 5v-3.5c0-1 .1-1.4-.5-2 3.4-.4 7-1.7 7-7.5a5.7 5.7 0 0 0-1.5-4 5.4 5.4 0 0 0-.1-4S18.6-.1 15.5 2a14 14 0 0 0-7 0C5.4-.1 4.1.3 4.1.3A5.4 5.4 0 0 0 4 4.3a5.7 5.7 0 0 0-1.5 4c0 5.8 3.6 7.1 7 7.5-.6.6-.6 1.2-.5 2V21',
};
