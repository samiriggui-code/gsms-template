<script setup lang="ts">
// En-tête partagé avec la doc (classes wk-* de shared/header.css).
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { headerIcons, siteBrand, siteNavigation } from '../../../../shared/header'
import BrandMark from './BrandMark.vue'
import { APP_URL } from '@/data/site'

const THEME_KEY = 'vitepress-theme-appearance'
const open = ref(false)
const dark = ref(false)
const menuButton = ref<HTMLButtonElement>()
let observer: MutationObserver | undefined

onMounted(() => {
  const sync = () => { dark.value = document.documentElement.classList.contains('dark') }
  sync()
  observer = new MutationObserver(sync)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
})
onBeforeUnmount(() => observer?.disconnect())

function toggleTheme() {
  const next = !document.documentElement.classList.contains('dark')
  document.documentElement.classList.toggle('dark', next)
  try { localStorage.setItem(THEME_KEY, next ? 'dark' : 'light') } catch { /* le changement reste visible */ }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    open.value = false
    menuButton.value?.focus()
  }
}
</script>

<template>
  <header class="wk-header" @keydown="onKeydown">
    <div class="wk-header-inner">
      <a class="wk-brand" href="/" target="_self" aria-label="Accueil GsKnora">
        <BrandMark />
        <span class="wk-brand-lockup">
          <span class="wk-brand-name">{{ siteBrand.name }}</span>
          <span class="wk-brand-tagline">{{ siteBrand.tagline }}</span>
        </span>
      </a>
      <nav id="main-navigation" :class="['wk-navigation', open && 'is-open']" aria-label="Navigation principale" @click="open = false">
        <template v-for="item in siteNavigation" :key="item.href">
          <div v-if="item.children?.length" class="wk-nav-menu">
            <a :href="item.href">{{ item.label }}<span v-if="item.badge" class="wk-new-label">{{ item.badge }}</span></a>
            <button type="button" class="wk-nav-caret" :aria-label="`Rubrique ${item.label}`">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="headerIcons.chevron" /></svg>
            </button>
            <div class="wk-nav-dropdown">
              <a v-for="child in item.children" :key="child.href" :href="child.href">{{ child.label }}</a>
            </div>
          </div>
          <a v-else :href="item.href">{{ item.label }}<span v-if="item.badge" class="wk-new-label">{{ item.badge }}</span></a>
        </template>
      </nav>
      <button class="wk-theme-toggle" type="button" role="switch" :aria-checked="dark"
        :aria-label="dark ? 'Passer en mode clair' : 'Passer en mode sombre'" @click="toggleTheme">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="dark ? headerIcons.moon : headerIcons.sun" /></svg>
      </button>
      <a class="wk-header-github" :href="APP_URL" target="_blank" rel="noreferrer" title="Se connecter">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="headerIcons.external" /></svg>
        <span>Se connecter</span>
      </a>
      <button ref="menuButton" type="button" class="wk-menu-toggle" :aria-label="open ? 'Fermer le menu' : 'Ouvrir le menu'"
        :aria-expanded="open" aria-controls="main-navigation" @click="open = !open">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="open ? headerIcons.close : headerIcons.menu" /></svg>
      </button>
    </div>
  </header>
</template>
