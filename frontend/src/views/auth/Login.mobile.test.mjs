import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = readFileSync(new URL('./Login.vue', import.meta.url), 'utf8')
const brandLogo = readFileSync(new URL('../../components/gs/BrandLogo.vue', import.meta.url), 'utf8')
const template = source.slice(0, source.indexOf('<script'))

test('phone login shows the form alone; the showcase only appears from lg', () => {
  assert.match(template, /<aside class="login-showcase[^"]*\bhidden\b[^"]*\blg:flex\b/)
  assert.ok(template.indexOf('class="form-section') > template.indexOf('<aside'), 'form section follows the desktop-only showcase')
})

test('narrow login headers hide link labels to avoid overlapping the logo', () => {
  assert.match(template, /class="link-text max-sm:hidden"/)
})

test('login page is built with shadcn-vue, not TDesign', () => {
  assert.doesNotMatch(template, /<t-[a-z]/)
  assert.doesNotMatch(source, /from 'tdesign-vue-next'/)
  assert.match(source, /from '@\/components\/ui\/button'/)
})

test('login page uses GSMS brand assets and public site links', () => {
  assert.doesNotMatch(source, /weknora\.png/)
  assert.doesNotMatch(source, /github\.com\/Tencent\/WeKnora/)
  assert.doesNotMatch(source, /weknora\.weixin\.qq\.com/)
  // Logo de marque aux couleurs du thème (BrandLogo reprend assets/brand/logo-transparent.svg).
  assert.match(source, /<BrandLogo\b/)
  assert.match(brandLogo, /@\/assets\/brand\/logo-transparent\.svg\?raw/)
  assert.match(source, /publicSiteUrl\(\)/)
})
