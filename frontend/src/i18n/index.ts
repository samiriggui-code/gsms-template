import { watch } from 'vue'
import { createI18n } from 'vue-i18n'
import frFR from './locales/fr-FR.ts'
import enUS from './locales/en-US.ts'
import espaceIaFR from '@/views/espace-ia/i18n/fr-FR'
import espaceIaEN from '@/views/espace-ia/i18n/en-US'
import conversationsFR from '@/views/conversations/i18n/fr-FR'
import conversationsEN from '@/views/conversations/i18n/en-US'
import pageKitFR from '@/components/page-kit/i18n/fr-FR'
import pageKitEN from '@/components/page-kit/i18n/en-US'
import { isSupportedLocale, resolveDefaultLocale, syncDocumentHtmlLang } from './resolveDefaultLocale.ts'
import { pluralRules } from './pluralizationRules.ts'

const messages = {
  'fr-FR': { ...frFR, espaceIa: espaceIaFR, pageKit: pageKitFR, conversations: conversationsFR },
  'en-US': { ...enUS, espaceIa: espaceIaEN, pageKit: pageKitEN, conversations: conversationsEN },
}

// User's explicit past choice wins (when still offered); otherwise use the deployment default.
const storedLocale = localStorage.getItem('locale')
const savedLocale = storedLocale && isSupportedLocale(storedLocale) ? storedLocale : resolveDefaultLocale(
  window.__RUNTIME_CONFIG__?.DEFAULT_LOCALE,
  import.meta.env.VITE_DEFAULT_LOCALE,
)

const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'en-US',
  globalInjection: true,
  pluralRules,
  // Some translations intentionally embed `<strong>` markup (e.g. agent step summaries).
  // We render them via v-html with our own sanitization, so silence vue-i18n's HTML warning
  // to avoid flooding the console and slowing renders during history loads.
  warnHtmlMessage: false,
  messages
})

syncDocumentHtmlLang(savedLocale)
watch(i18n.global.locale, (next) => {
  syncDocumentHtmlLang(typeof next === 'string' ? next : String(next))
})

export default i18n
