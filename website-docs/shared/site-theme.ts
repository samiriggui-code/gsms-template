// Dresses a page of the shipped site (homepage, docs) with the colour theme of
// the workspace chosen in the app (Settings → General → Public site). Without a
// choice, or when the app cannot be reached, the page keeps the colours of
// brand.css. The last theme is kept in localStorage so it shows at once on the
// next visit, before the app answers.
export type SitePage = 'homepage' | 'docs';

type Vars = Record<string, string>;
type SiteThemeResponse = { enabled: boolean; theme?: Vars; light?: Vars; dark?: Vars };

const STYLE_ID = 'wk-site-theme';
const SAFE_NAME = /^[a-z][a-z0-9-]{0,63}$/;
const UNSAFE_VALUE = /[;{}<>\\]/;

function clean(vars: Vars | undefined): Vars {
  const out: Vars = {};
  for (const [k, v] of Object.entries(vars ?? {})) {
    const value = String(v ?? '').trim();
    if (SAFE_NAME.test(k) && value && value.length <= 400 && !UNSAFE_VALUE.test(value)) out[k] = value;
  }
  return out;
}

const mix = (a: string, pct: number, b: string) => `color-mix(in oklab, ${a} ${pct}%, ${b})`;

/** The site tokens (--wk-*) of one mode, derived from the shadcn variables of the theme. */
function siteTokens(c: Vars): Vars {
  const bg = c.background;
  const fg = c.foreground;
  if (!bg || !fg || !c.primary) return {};
  const card = c.card || bg;
  const muted = c.muted || mix(fg, 5, bg);
  const mutedFg = c['muted-foreground'] || mix(fg, 62, bg);
  const border = c.border || mix(fg, 14, bg);
  return {
    'wk-ink': fg,
    'wk-ink-deep': c['card-foreground'] || fg,
    'wk-ink-soft': mix(fg, 70, mutedFg),
    'wk-ink-mute': mutedFg,
    'wk-gold': c.primary,
    'wk-gold-light': mix(c.primary, 75, bg),
    'wk-paper': bg,
    'wk-paper-2': mix(muted, 50, bg),
    'wk-paper-3': muted,
    'wk-rule': border,
    'wk-rule-soft': mix(border, 60, bg),
    'wk-surface': card,
    'wk-header': `color-mix(in srgb, ${bg} 85%, transparent)`,
    'wk-button-hover': fg,
    'wk-accent-text': c.primary,
    'wk-accent-border': `color-mix(in srgb, ${c.primary} 30%, transparent)`,
    'wk-logo-ground': bg,
    ...(c['primary-foreground'] ? { 'primary-foreground': c['primary-foreground'] } : {}),
  };
}

function declarations(vars: Vars): string {
  return Object.entries(vars).map(([k, v]) => `  --${k}: ${v};`).join('\n');
}

/** The style sheet of a theme; empty when the theme lacks its main colours. */
export function buildSiteThemeCss(data: SiteThemeResponse): string {
  const shared = clean(data.theme);
  const light = siteTokens(clean(data.light));
  if (!Object.keys(light).length) return '';
  const common: Vars = {};
  if (shared.radius) {
    common['wk-radius'] = shared.radius;
    common.radius = shared.radius;
  }
  if (shared['font-sans']) common['wk-font-sans'] = shared['font-sans'];
  if (shared['font-mono']) common['wk-font-mono'] = shared['font-mono'];
  // Stronger than :root and html.dark of brand.css and of the page styles.
  let css = `:root:root {\n${declarations({ ...common, ...light })}\n}\n`;
  const dark = siteTokens(clean(data.dark));
  if (Object.keys(dark).length) css += `:root:root.dark {\n${declarations(dark)}\n}\n`;
  return css;
}

function cacheKey(page: SitePage) {
  return `wk_site_theme_${page}`;
}

function inject(css: string) {
  let el = document.getElementById(STYLE_ID) as HTMLStyleElement | null;
  if (!css) {
    el?.remove();
    return;
  }
  if (!el) {
    el = document.createElement('style');
    el.id = STYLE_ID;
  }
  el.textContent = css;
  document.head.appendChild(el); // last in <head>, after the page styles
}

function readCache(page: SitePage): string {
  try {
    return localStorage.getItem(cacheKey(page)) ?? '';
  } catch {
    return '';
  }
}

function writeCache(page: SitePage, css: string) {
  try {
    if (css) localStorage.setItem(cacheKey(page), css);
    else localStorage.removeItem(cacheKey(page));
  } catch {
    // Storage unavailable: the theme is fetched again next time.
  }
}

/** Applies the last known theme at once, then the one the app gives. */
export async function applySiteTheme(page: SitePage, appUrl: string): Promise<void> {
  if (typeof window === 'undefined') return;
  inject(readCache(page));
  try {
    const response = await fetch(`${appUrl}/api/v1/site-theme/${page}`);
    if (!response.ok) return;
    const data = (await response.json()) as SiteThemeResponse;
    const css = data.enabled ? buildSiteThemeCss(data) : '';
    writeCache(page, css);
    inject(css);
  } catch {
    // The app is unreachable: keep what is shown.
  }
}
