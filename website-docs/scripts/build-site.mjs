import { spawnSync } from 'node:child_process';
import { cpSync, rmSync, existsSync } from 'node:fs';
import { resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
function run(dir, script, args = []) {
  const npmCLI = process.env.npm_execpath;
  if (!npmCLI) throw new Error('Run the site build through npm so npm_execpath is available.');
  const result = spawnSync(process.execPath, [npmCLI, 'run', script, ...(args.length ? ['--', ...args] : [])], { cwd: resolve(root, dir), stdio: 'inherit' });
  if (result.error) throw new Error(`Could not run npm ${script}: ${result.error.message}`);
  if (result.status !== 0) process.exit(result.status || 1);
}
for (const dir of ['landing', '.']) {
  if (!existsSync(resolve(root, dir, 'node_modules'))) throw new Error('Dependencies missing. Run npm run setup first.');
}
// Landing Vue + Vite, pré-rendue : / et /docs/models/ (benchmarks).
// Ses fichiers sont sous /docs/_home/ : le routeur amont ne transmet que `/` et `/docs/`.
run('landing', 'build');
run('.', 'check:docs');
run('.', 'build:docs');
const output = resolve(root, 'landing/dist');
cpSync(resolve(root, '.vitepress/dist'), resolve(output, 'docs'), { recursive: true });
// Keep a sibling .html file so /docs/models resolves without a trailing slash.
const modelsIndex = resolve(output, 'docs/models/index.html');
if (existsSync(modelsIndex)) cpSync(modelsIndex, resolve(output, 'docs/models.html'));
run('landing', 'audit:content', [output]);
if (process.env.WEKNORA_SKIP_SITE_LINK_CHECK === '1') {
  console.warn('Skipping unified site link check (WEKNORA_SKIP_SITE_LINK_CHECK=1)');
} else {
  const check = spawnSync(process.execPath, ['scripts/check-site.mjs', output], { cwd: root, stdio: 'inherit' });
  if (check.status !== 0) process.exit(check.status || 1);
}
// Update the deployment directory only after both applications and their links pass.
const destination = resolve(root, 'static-site');
rmSync(destination, { recursive: true, force: true });
cpSync(output, destination, { recursive: true });
console.log('Unified site ready: static-site/ (landing + /docs/).');
