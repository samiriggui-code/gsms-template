import { createSSRApp } from 'vue'
import App from './App.vue'
import { APP_URL } from './data/company'
import { applySiteTheme } from '../../shared/site-theme'
import './style.css'

// Couleurs du thème de l'espace choisi dans l'app (Paramètres généraux → Site public), sinon celles d'origine.
void applySiteTheme('homepage', APP_URL)

// La page est pré-rendue au build (scripts/prerender.mjs) : on hydrate le HTML existant.
createSSRApp(App).mount('#app')
