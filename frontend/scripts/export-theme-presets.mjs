// Copie les thèmes prédéfinis (src/theme/presets.ts) dans internal/types/ui_theme_presets.json,
// que le serveur embarque pour habiller la landing et la documentation avec le thème d'un espace.
// À relancer après toute modification de presets.ts :
//   node scripts/export-theme-presets.mjs   (depuis frontend/)
// Le test colorTheme.test.ts échoue tant que les deux fichiers ne correspondent pas.
import { writeFileSync } from 'node:fs'
import { COLOR_THEME_PRESETS } from '../src/theme/presets.ts'

const out = new URL('../../internal/types/ui_theme_presets.json', import.meta.url)
const data = COLOR_THEME_PRESETS.map(({ id, name, theme, light, dark }) => ({ id, name, theme, light, dark }))
writeFileSync(out, JSON.stringify(data, null, 2) + '\n')
console.log(`${data.length} thèmes écrits dans ${out.pathname}`)
