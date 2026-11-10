import assert from 'node:assert/strict';
import { readFile, stat } from 'node:fs/promises';
import { join } from 'node:path';

const output = join(process.cwd(), 'out');
const html = await readFile(join(output, 'index.html'), 'utf8');
const visible = html.replace(/<script\b[^>]*>[\s\S]*?<\/script>/g, '').replace(/<[^>]+>/g, '');
assert.equal((html.match(/<h1\b/g) || []).length, 1, 'The homepage must have one main heading');
for (const term of ['Global-IT-SS', 'orchestrée avec exigence', 'Neuf expertises', 'Moteur IA', 'Trouvez la bonne réponse', 'mettez la connaissance en action', 'RAG', 'Agent', 'Pilotage', 'Garde-fous', 'Évaluations', 'Coûts et usage', 'Automatisations', 'Citation à la source', 'Mémoire longue durée', 'MCP Server', 'Confluence', 'GitLab', 'Seafile', 'LiteLLM', 'OpenRouter', 'Espace pro', 'Licences et crédits']) {
  assert.ok(visible.includes(term), `Missing product content: ${term}`);
}
// GsKnora only: no upstream branding, Chinese platforms or retired release notes on the homepage.
for (const term of ['WeKnora', 'Tencent', 'WeChat', 'Lighthouse', 'v0.9.0', 'Feishu', 'DingTalk', 'WeCom', 'BrowserSkill', '三套', '方案选择', '历史 Demo', '成为行动力']) {
  assert.ok(!visible.includes(term), `Retired content still visible: ${term}`);
}
assert.ok(!html.includes('github.com/Tencent'), 'No link to the upstream repository');
assert.ok(!/<video\b/.test(html), 'The homepage shows screenshots of the app, not the upstream films');
for (const [section, shots] of [
  ['product', ['gs-knowledge-bases']],
  ['work', ['gs-knowledge-bases', 'gs-agents', 'gs-automations']],
  ['pilotage', ['gs-guardrails', 'gs-pilotage-evaluations', 'gs-pilotage-costs']],
]) {
  const block = html.match(new RegExp(`<section id="${section}"[\\s\\S]*?</section>`))?.[0];
  assert.ok(block, `Missing section: #${section}`);
  for (const shot of shots) assert.ok(block.includes(`${shot}`), `Missing screenshot in #${section}: ${shot}`);
}
const ecosystem = html.match(/<section id="ecosystem"[\s\S]*?<\/section>/)?.[0];
assert.ok(ecosystem?.includes('Partager les connaissances via le serveur MCP') && ecosystem.includes('/docs/03-features/08-mcp.html'), 'Keep MCP Server in the integrations section');
const ids = new Set([...html.matchAll(/\bid="([^"]+)"/g)].map(match => match[1]));
for (const [, anchor] of html.matchAll(/href="#([^"]+)"/g)) {
  assert.ok(ids.has(anchor), `Missing navigation target: #${anchor}`);
}
const assets = new Set([...html.matchAll(/(?:src|href|poster)="(\/[^"?#]*)/g)].map(match => match[1]));
for (const asset of assets) {
  const path = join(output, decodeURIComponent(asset));
  let file = await stat(path);
  if (file.isDirectory()) file = await stat(join(path, 'index.html'));
  assert.ok(file.isFile() && file.size > 0, `Missing local asset: ${asset}`);
}
const pendingShots = [...html.matchAll(/website-docs\/homepage\/public(\/docs\/_home\/product\/[\w.-]+)/g)].map(match => match[1]);
// Gallery slides without a file render their placeholder only once selected; read the flag from the page data.
for (const [, image] of html.matchAll(/\\?"image\\?":\\?"([\w-]+)\\?"[^{}]*?\\?"available\\?":false/g)) pendingShots.push(`/docs/_home/product/${image}.png`);
if (pendingShots.length) console.warn(`Product screenshots still pending (placeholder shown): ${[...new Set(pendingShots)].join(', ')}`);
assert.match(html, /aria-controls="main-navigation"/);
console.log(`Homepage audit passed: product content, GsKnora screenshots, navigation anchors, ${assets.size} local assets, and retired design choices.`);
