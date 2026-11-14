import { createApp, h } from 'vue'
import { createI18n } from 'vue-i18n'
import '@/assets/theme/theme.css'
import '@/assets/theme/shadcn.css'
import { TooltipProvider } from '@/components/ui/tooltip'
import Harness from './Harness.vue'
createApp({ render: () => h(TooltipProvider, null, () => h(Harness)) }).use(createI18n({ legacy: false, locale: 'en', messages: { en: {
  preview: { zoomOut: 'Zoom out', zoomIn: 'Zoom in', loadFailed: 'Load failed' },
  chat: { referenceSourcePrevious: 'Previous location', referenceSourceNext: 'Next location' },
} } })).mount('#app')
