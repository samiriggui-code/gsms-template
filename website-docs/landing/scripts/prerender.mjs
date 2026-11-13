// Pré-rendu : injecte le HTML de chaque page dans dist/ (référencement, premier affichage).
import { readFileSync, rmSync, writeFileSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const { render } = await import(pathToFileURL(resolve(root, 'dist-ssr/entry-server.js')).href)
for (const [page, file] of [['home', 'dist/index.html'], ['models', 'dist/docs/models/index.html']]) {
  const path = resolve(root, file)
  const html = readFileSync(path, 'utf8')
  if (!html.includes('<!--app-html-->')) throw new Error(`Marqueur <!--app-html--> absent de ${file}`)
  writeFileSync(path, html.replace('<!--app-html-->', await render(page)))
  console.log(`Pré-rendu : ${file}`)
}
rmSync(resolve(root, 'dist-ssr'), { recursive: true, force: true })
