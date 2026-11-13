import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'
import App from './App.vue'
import ModelsPage from './pages/ModelsPage.vue'

/** Rendu HTML des pages, utilisé une seule fois au build pour le référencement. */
export async function render(page: 'home' | 'models' = 'home'): Promise<string> {
  return renderToString(createSSRApp(page === 'models' ? ModelsPage : App))
}
