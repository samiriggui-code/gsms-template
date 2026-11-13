/// <reference types="vite/client" />
// Noms hérités de l'ancienne landing Next.js, gardés pour ne pas toucher au .env du VPS.
interface ImportMetaEnv { readonly NEXT_PUBLIC_APP_URL?: string; readonly NEXT_PUBLIC_API_URL?: string }

// shared/header.ts lit process.env côté VitePress ; absent dans le navigateur.
declare const process: { env: Record<string, string | undefined> } | undefined
