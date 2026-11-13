import { createSSRApp } from 'vue'
import App from './App.vue'
import './style.css'

// La page est pré-rendue au build (scripts/prerender.mjs) : on hydrate le HTML existant.
createSSRApp(App).mount('#app')
