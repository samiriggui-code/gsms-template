import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// La page est servie à « / » ; ses fichiers sous /docs/_home/ (le routeur amont ne
// transmet que « / » et « /docs/ »). Les images de marque viennent de public/docs/_home/.
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  // Mêmes variables que l'ancienne landing Next.js (docker-compose, .env du VPS).
  envPrefix: ['VITE_', 'NEXT_PUBLIC_'],
  build: {
    assetsDir: 'docs/_home/assets',
    // Deux pages : la landing (/) et les benchmarks (/docs/models/).
    rollupOptions: { input: { main: 'index.html', models: 'docs/models/index.html' } },
  },
  server: { fs: { allow: ['..'] } },
})
