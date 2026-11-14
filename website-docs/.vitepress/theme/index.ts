import { h } from 'vue'
import type { Theme } from 'vitepress'
import DefaultTheme from 'vitepress/theme-without-fonts'
import SiteHeader from './SiteHeader.vue'
import SidebarNavigationSync from './SidebarNavigationSync.vue'
import MermaidZoom from './MermaidZoom.vue'
import Screenshot from './Screenshot.vue'
import { proAppUrl } from '../../shared/header'
import { mountSiteChat } from '../../shared/site-chat'
import { applySiteTheme } from '../../shared/site-theme'
import './style.css'

declare const __SITE_APP_URL__: string

export default {
  extends: DefaultTheme,
  Layout: () => h(DefaultTheme.Layout, null, {
    'layout-bottom': () => h(MermaidZoom),
    'layout-top': () => h(SiteHeader),
    'sidebar-nav-before': () => h(SidebarNavigationSync),
  }),
  enhanceApp({ app }) {
    app.component('Screenshot', Screenshot)
    if (!import.meta.env.SSR) {
      void applySiteTheme('docs', __SITE_APP_URL__ || proAppUrl)
      void mountSiteChat('docs', __SITE_APP_URL__ || proAppUrl)
    }
  },
} satisfies Theme
