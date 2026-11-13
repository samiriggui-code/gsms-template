import { createSSRApp } from 'vue'
import ModelsPage from './pages/ModelsPage.vue'
import './style.css'

// Page pré-rendue (scripts/prerender.mjs) : on hydrate le HTML existant.
createSSRApp(ModelsPage).mount('#app')
