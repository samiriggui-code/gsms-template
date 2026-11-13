<script setup lang="ts">
// Page « Benchmarks » (/docs/models/) : tableaux statiques, onglets et barres de score.
import { onBeforeUnmount, onMounted, ref } from 'vue'
import SiteHeader from '@/components/site/SiteHeader.vue'

const root = ref<HTMLElement>()
const cleanups: Array<() => void> = []

function paintMetricBars(el: ParentNode) {
  el.querySelectorAll('tbody[data-bar-col]').forEach((tbody) => {
    const cells = Array.from(tbody.querySelectorAll<HTMLElement>('td.metric[data-v]'))
    if (!cells.length) return
    const vals = cells.map(cell => parseFloat(cell.dataset.v || '0'))
    const max = Math.max(...vals)
    const min = Math.min(...vals)
    const span = max - min || 1
    cells.forEach((cell) => {
      const bar = cell.querySelector<HTMLElement>('.bar i')
      if (bar) bar.style.width = `${(12 + ((parseFloat(cell.dataset.v || '0') - min) / span) * 88).toFixed(1)}%`
    })
  })
}

function scrollToSection(behavior: ScrollBehavior) {
  const id = window.location.hash.replace(/^#/, '')
  if (!id) return
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : behavior
  document.getElementById(id)?.scrollIntoView({ behavior: motion, block: 'start' })
}

onMounted(() => {
  const el = root.value
  if (!el) return
  paintMetricBars(el)
  el.querySelectorAll<HTMLElement>('[data-tabs]').forEach((bar) => {
    const onClick = (event: Event) => {
      const btn = (event.target as HTMLElement).closest<HTMLElement>('.tab')
      if (!btn) return
      bar.querySelectorAll('.tab').forEach(tab => tab.setAttribute('aria-selected', String(tab === btn)))
      el.querySelectorAll<HTMLElement>(`.panel[data-group="${bar.dataset.tabs}"]`).forEach((panel) => { panel.hidden = panel.id !== btn.dataset.panel })
    }
    bar.addEventListener('click', onClick)
    cleanups.push(() => bar.removeEventListener('click', onClick))
  })
  const onHash = () => scrollToSection('smooth')
  window.addEventListener('hashchange', onHash)
  cleanups.push(() => window.removeEventListener('hashchange', onHash))
  scrollToSection('auto')
})
onBeforeUnmount(() => cleanups.forEach(fn => fn()))
</script>

<template>
  <div ref="root" class="wk-models">
    <a class="skip-link" href="#models-main">Aller au contenu</a>
    <SiteHeader />
<div id="models-main">
<header class="hero">
  <div class="wrap hero-in">
    <h1>Classement des modèles</h1>
    <p class="lead">
      Sur les mêmes jeux de données et paramètres, comparaison des performances <strong>Chat</strong>, <strong>Embed</strong> et <strong>Rerank</strong>, avec classements par métrique.
    </p>
  </div>
</header>

<main class="wrap">

  <!-- ================= 1. Chat ================= -->
  <section id="llm">
    <div class="sec-head">
      <span class="sec-idx">01</span>
      <h2>LLM</h2>
      <span class="sec-sub">Recherche et rerank fixes — seul le modèle Chat varie</span>
    </div>
    <div class="tabs" role="tablist" data-tabs="chat">
      <button class="tab" role="tab" aria-selected="true" data-panel="chat-agent">Raisonnement agent</button>
      <button class="tab" role="tab" aria-selected="false" data-panel="chat-knowledge">Q&amp;R rapide</button>
    </div>

    <!-- 1.1 -->
    <div class="panel" id="chat-agent" data-group="chat">
      <div class="card">
        <div class="card-head">
          <h3>Raisonnement agent</h3>
          <span class="tag key">Tri : score composite 6:3:1</span>
        </div>
        <div class="card-body">
          <div class="scroll">
            <table>
              <thead><tr>
                <th class="rank">#</th><th>Chat</th><th>Think Effort</th>
                <th class="num metric">Score composite</th><th class="num">correctness</th><th class="num">completeness</th><th class="num">constraint</th>
                <th class="num">Taux hit corpus</th><th class="num">Corpus moy.</th><th class="num">P50 itérations</th><th class="num">P50 tokens</th>
              </tr></thead>
              <tbody data-bar-col="2">
                <tr class="lead-row"><td><span class="rk top">1</span></td><td class="model">Grok 4.7</td><td class="dim">défaut (high)</td><td class="metric" data-v="4.23"><span class="v">4.23</span><span class="bar"><i></i></span></td><td class="num">4.04</td><td class="num">4.41</td><td class="num">4.80</td><td class="num">95.19%</td><td class="num">3.69</td><td class="num">4</td><td class="num">344</td></tr>
                <tr class="lead-row"><td><span class="rk top2">2</span></td><td class="model">GPT-6 Astra</td><td class="dim">défaut (medium)</td><td class="metric" data-v="4.04"><span class="v">4.04</span><span class="bar"><i></i></span></td><td class="num">3.95</td><td class="num">3.93</td><td class="num">4.88</td><td class="num">85.19%</td><td class="num">1.76</td><td class="num">4</td><td class="num">217</td></tr>
                <tr><td><span class="rk top2">3</span></td><td class="model">Claude Opus 5</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.89"><span class="v">3.89</span><span class="bar"><i></i></span></td><td class="num">3.57</td><td class="num">4.42</td><td class="num">4.16</td><td class="num">94.09%</td><td class="num">4.70</td><td class="num">6</td><td class="num">702</td></tr>
                <tr><td><span class="rk">4</span></td><td class="model">GLM-5.3</td><td class="dim">high</td><td class="metric" data-v="3.85"><span class="v">3.85</span><span class="bar"><i></i></span></td><td class="num">3.50</td><td class="num">4.26</td><td class="num">4.70</td><td class="num">90.92%</td><td class="num">2.64</td><td class="num">4</td><td class="num">475</td></tr>
                <tr><td><span class="rk">5</span></td><td class="model">DeepSeek-V4.1-Flash</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.78"><span class="v">3.78</span><span class="bar"><i></i></span></td><td class="num">3.45</td><td class="num">4.30</td><td class="num">4.15</td><td class="num">92.93%</td><td class="num">3.26</td><td class="num">4</td><td class="num">654</td></tr>
                <tr><td><span class="rk">6</span></td><td class="model">GLM-5.3-Flash</td><td class="dim">high</td><td class="metric" data-v="3.75"><span class="v">3.75</span><span class="bar"><i></i></span></td><td class="num">3.35</td><td class="num">4.26</td><td class="num">4.61</td><td class="num">87.81%</td><td class="num">2.47</td><td class="num">4</td><td class="num">507</td></tr>
                <tr><td><span class="rk">7</span></td><td class="model">Hunyuan-3</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.74"><span class="v">3.74</span><span class="bar"><i></i></span></td><td class="num">3.39</td><td class="num">4.19</td><td class="num">4.55</td><td class="num">88.30%</td><td class="num">2.74</td><td class="num">4</td><td class="num">574</td></tr>
                <tr><td><span class="rk">8</span></td><td class="model">Hunyuan-4-preview</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.72"><span class="v">3.72</span><span class="bar"><i></i></span></td><td class="num">3.30</td><td class="num">4.39</td><td class="num">4.22</td><td class="num">94.82%</td><td class="num">4.04</td><td class="num">8</td><td class="num">696</td></tr>
                <tr><td><span class="rk">9</span></td><td class="model">Qwen3.8-Flash-Next</td><td class="dim">défaut (xhigh)</td><td class="metric" data-v="3.69"><span class="v">3.69</span><span class="bar"><i></i></span></td><td class="num">3.30</td><td class="num">4.29</td><td class="num">4.26</td><td class="num">92.81%</td><td class="num">3.69</td><td class="num">6</td><td class="num">601</td></tr>
                <tr><td><span class="rk">10</span></td><td class="model">Gemini-3.8-Flash</td><td class="dim">défaut (medium)</td><td class="metric" data-v="3.62"><span class="v">3.62</span><span class="bar"><i></i></span></td><td class="num">3.23</td><td class="num">4.05</td><td class="num">4.72</td><td class="num">86.17%</td><td class="num">2.08</td><td class="num">3</td><td class="num">391</td></tr>
                <tr><td><span class="rk">11</span></td><td class="model">GPT-5.6 Sol</td><td class="dim">défaut (medium)</td><td class="metric" data-v="3.59"><span class="v">3.59</span><span class="bar"><i></i></span></td><td class="num">3.26</td><td class="num">3.81</td><td class="num">4.89</td><td class="num">85.37%</td><td class="num">2.00</td><td class="num">4</td><td class="num">225</td></tr>
              </tbody>
            </table>
          </div>
          <div class="note">
            <strong>Recommandations</strong>
            <ul>
              <li><strong>Qualité : Grok 4.7</strong> — meilleur score composite, réponses plus fidèles à la base.</li>
              <li><strong>Open source : GLM-5.3</strong> — 4ᵉ au composite, peu d’itérations et volume de tokens modéré.</li>
            </ul>
          </div>
          <dl class="kv">
            <div><dt>correctness</dt><dd><b>Les affirmations sont-elles étayées par les preuves ?</b></dd></div>
            <div><dt>completeness</dt><dd><b>Les sous-questions clés sont-elles couvertes ?</b></dd></div>
            <div><dt>constraint</dt><dd><b>Les contraintes explicites sont-elles respectées ?</b></dd></div>
            <div><dt>Jeu de données</dt><dd><b>Benchmark GsKnora</b></dd></div>
            <div><dt>Modèle juge</dt><dd><b>GPT-6 Astra</b></dd></div>
            <div><dt>Découpage</dt><dd><code>chunk_size=1000</code>, <code>chunk_overlap=200</code></dd></div>
            <div><dt>Embed</dt><dd><b>nvidia/Nemotron-3-Embed-8B-BF16</b></dd></div>
            <div><dt>Rerank</dt><dd><b>Qwen/Qwen3-Reranker-8B</b></dd></div>
            <div><dt>Paramètres de recherche</dt><dd><code>embedding_top_k=50</code>, <code>vector_threshold=0.27</code>, <code>rerank_top_k=8</code>, <code>rerank_threshold=0.3</code>, <code>keyword_threshold=0.3</code></dd></div>
          </dl>
        </div>
      </div>
    </div>

    <!-- 1.2 -->
    <div class="panel" id="chat-knowledge" data-group="chat" hidden>
      <div class="card">
        <div class="card-head">
          <h3>Q&amp;R rapide</h3>
          <span class="tag key">Tri : score composite 6:3:1</span>
        </div>
        <div class="card-body">
          <div class="scroll">
            <table>
              <thead><tr>
                <th class="rank">#</th><th>Chat</th><th>Think</th>
                <th class="num metric">Score composite</th><th class="num">correctness</th><th class="num">completeness</th><th class="num">constraint</th>
                <th class="num">P50 tokens</th>
              </tr></thead>
              <tbody data-bar-col="2">
                <tr class="lead-row"><td><span class="rk top">1</span></td><td class="model">GPT-6 Astra</td><td class="dim">défaut (medium)</td><td class="metric" data-v="4.20"><span class="v">4.20</span><span class="bar"><i></i></span></td><td class="num">4.37</td><td class="num">3.75</td><td class="num">4.50</td><td class="num">186</td></tr>
                <tr class="lead-row"><td><span class="rk top2">2</span></td><td class="model">GPT-5.6 Sol</td><td class="dim">défaut (medium)</td><td class="metric" data-v="3.99"><span class="v">3.99</span><span class="bar"><i></i></span></td><td class="num">4.03</td><td class="num">3.74</td><td class="num">4.55</td><td class="num">154</td></tr>
                <tr><td><span class="rk top2">3</span></td><td class="model">Gemini-3.8-Flash</td><td class="dim">défaut (medium)</td><td class="metric" data-v="3.98"><span class="v">3.98</span><span class="bar"><i></i></span></td><td class="num">4.00</td><td class="num">3.78</td><td class="num">4.45</td><td class="num">250</td></tr>
                <tr><td><span class="rk">4</span></td><td class="model">Hunyuan-3</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.96"><span class="v">3.96</span><span class="bar"><i></i></span></td><td class="num">4.00</td><td class="num">3.76</td><td class="num">4.32</td><td class="num">357</td></tr>
                <tr><td><span class="rk">5</span></td><td class="model">DeepSeek-V4.1-Flash</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.93"><span class="v">3.93</span><span class="bar"><i></i></span></td><td class="num">3.94</td><td class="num">3.79</td><td class="num">4.26</td><td class="num">378</td></tr>
                <tr><td><span class="rk">6</span></td><td class="model">Hunyuan-4-preview</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.93"><span class="v">3.93</span><span class="bar"><i></i></span></td><td class="num">3.98</td><td class="num">3.80</td><td class="num">4.02</td><td class="num">589</td></tr>
                <tr><td><span class="rk">7</span></td><td class="model">Qwen3.8-Flash-Next</td><td class="dim">défaut (xhigh)</td><td class="metric" data-v="3.88"><span class="v">3.88</span><span class="bar"><i></i></span></td><td class="num">3.86</td><td class="num">3.75</td><td class="num">4.35</td><td class="num">293</td></tr>
                <tr><td><span class="rk">8</span></td><td class="model">GLM-5.3-Flash</td><td class="dim">high</td><td class="metric" data-v="3.85"><span class="v">3.85</span><span class="bar"><i></i></span></td><td class="num">3.76</td><td class="num">3.84</td><td class="num">4.38</td><td class="num">375</td></tr>
                <tr><td><span class="rk">9</span></td><td class="model">GLM-5.3</td><td class="dim">high</td><td class="metric" data-v="3.83"><span class="v">3.83</span><span class="bar"><i></i></span></td><td class="num">3.74</td><td class="num">3.84</td><td class="num">4.38</td><td class="num">391</td></tr>
                <tr><td><span class="rk">10</span></td><td class="model">Grok 4.7</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.82"><span class="v">3.82</span><span class="bar"><i></i></span></td><td class="num">3.80</td><td class="num">3.71</td><td class="num">4.25</td><td class="num">270</td></tr>
                <tr><td><span class="rk">11</span></td><td class="model">Claude Opus 5</td><td class="dim">défaut (high)</td><td class="metric" data-v="3.73"><span class="v">3.73</span><span class="bar"><i></i></span></td><td class="num">3.61</td><td class="num">3.88</td><td class="num">3.98</td><td class="num">604</td></tr>
              </tbody>
            </table>
          </div>
          <div class="note">
            <strong>Recommandations</strong>
            <ul>
              <li><strong>Qualité : GPT-6 Astra</strong> — 1ᵉʳ au score composite.</li>
              <li><strong>Open source : Hunyuan-3</strong> — dans le second peloton au composite.</li>
            </ul>
          </div>
          <dl class="kv">
            <div><dt>correctness</dt><dd><b>Les affirmations sont-elles étayées par les preuves ?</b></dd></div>
            <div><dt>completeness</dt><dd><b>Les sous-questions clés sont-elles couvertes ?</b></dd></div>
            <div><dt>constraint</dt><dd><b>Les contraintes explicites sont-elles respectées ?</b></dd></div>
            <div><dt>Jeu de données</dt><dd><b>Benchmark GsKnora</b></dd></div>
            <div><dt>Modèle juge</dt><dd><b>GPT-6 Astra</b></dd></div>
            <div><dt>Découpage</dt><dd><code>chunk_size=1000</code>, <code>chunk_overlap=200</code></dd></div>
            <div><dt>Embed</dt><dd><b>nvidia/Nemotron-3-Embed-8B-BF16</b></dd></div>
            <div><dt>Rerank</dt><dd><b>Qwen/Qwen3-Reranker-8B</b></dd></div>
            <div><dt>Paramètres de recherche</dt><dd><code>embedding_top_k=50</code>, <code>vector_threshold=0.27</code>, <code>rerank_top_k=8</code>, <code>rerank_threshold=0.3</code>, <code>keyword_threshold=0.3</code></dd></div>
          </dl>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <h3>Lecture du classement</h3>
      </div>
      <div class="card-body">
        <dl class="kv">
          <div><dt>Leader en agent ≠ leader en Q&amp;R rapide</dt><dd>La Q&amp;R rapide génère une réponse dans un contexte fixe ; le raisonnement agent teste aussi la planification de recherche, les outils et la fusion des preuves. Les deux modes se complètent : agent pour les questions complexes, Q&amp;R rapide pour les simples.</dd></div>
        </dl>
        <dl class="kv">
          <div><dt>Biais d’auto-évaluation</dt><dd>L’auto-évaluation par GPT-6 Astra favorise ce modèle, mais une re-notation par Qwen3.8-27B reste corrélée (0,80 en Q&amp;R rapide, 0,89 en agent). Le classement indique les pelotons et écarts nets ; les petits écarts de rang méritent plusieurs juges ou une revue aveugle.</dd></div>
        </dl>
        <dl class="kv">
          <div><dt>Intensité de réflexion</dt><dd>Privilégier la configuration par défaut de l’API. Pour GLM, le défaut « max » dépasse souvent la limite de contexte (16 384) — nous avons abaissé d’un cran.</dd></div>
        </dl>
      </div>
    </div>
  </section>

  <!-- ================= 2. Embed ================= -->
  <section id="embed">
    <div class="sec-head">
      <span class="sec-idx">02</span>
      <h2>Embed</h2>
      <span class="sec-sub">Recherche vectorielle</span>
    </div>

    <div class="tabs" role="tablist" data-tabs="embed">
      <button class="tab" role="tab" aria-selected="true" data-panel="embed-rerank">2.1 Rappel</button>
      <button class="tab" role="tab" aria-selected="false" data-panel="embed-only">2.2 Classement</button>
    </div>

    <!-- 2.1 -->
    <div class="panel" id="embed-rerank" data-group="embed">
      <div class="card">
        <div class="card-head">
          <h3>Rappel</h3>
          <span class="tag key">Tri : Recall@100</span>
          <span class="tag">Cas : embed puis rerank — produit avec modèle de rerank</span>
        </div>
        <div class="card-body">
          <div class="scroll" style="margin-top: 0">
            <table>
              <thead><tr>
                <th class="rank">#</th><th>Modèle</th>
                <th class="num metric">Recall@100</th><th class="num">Recall@50</th><th class="num">Recall@10</th>
                <th class="num">retrieve k</th><th class="num">rerank / LLM k</th><th>vector_threshold</th>
              </tr></thead>
              <tbody data-bar-col="2">
                <tr class="lead-row"><td><span class="rk top">1</span></td><td class="model">nvidia/Nemotron-3-Embed-8B-BF16</td><td class="metric" data-v="0.92877"><span class="v">0.92877</span><span class="bar"><i></i></span></td><td class="num">0.91302</td><td class="num">0.85027</td><td class="num">50</td><td class="num">8</td><td class="dim">0.27</td></tr>
                <tr class="lead-row"><td><span class="rk top2">2</span></td><td class="model">tencent/KaLM-Embedding-Gemma3-12B-2511</td><td class="metric" data-v="0.92682"><span class="v">0.92682</span><span class="bar"><i></i></span></td><td class="num">0.90775</td><td class="num">0.82704</td><td class="num">50</td><td class="num">8</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk top2">3</span></td><td class="model">BAAI/bge-multilingual-gemma2</td><td class="metric" data-v="0.92134"><span class="v">0.92134</span><span class="bar"><i></i></span></td><td class="num">0.89952</td><td class="num">0.83392</td><td class="num">50</td><td class="num">8</td><td class="dim">0.25</td></tr>
                <tr><td><span class="rk">4</span></td><td class="model">nvidia/llama-embed-nemotron-8b</td><td class="metric" data-v="0.91899"><span class="v">0.91899</span><span class="bar"><i></i></span></td><td class="num">0.90133</td><td class="num">0.83465</td><td class="num">50</td><td class="num">8</td><td class="dim">0.28</td></tr>
                <tr><td><span class="rk">5</span></td><td class="model">Qwen/Qwen3-Embedding-8B</td><td class="metric" data-v="0.91704"><span class="v">0.91704</span><span class="bar"><i></i></span></td><td class="num">0.89429</td><td class="num">0.81379</td><td class="num">50–100</td><td class="num">8</td><td class="dim">0.44</td></tr>
                <tr><td><span class="rk">6</span></td><td class="model">infly/inf-retriever-v1</td><td class="metric" data-v="0.91663"><span class="v">0.91663</span><span class="bar"><i></i></span></td><td class="num">0.89984</td><td class="num">0.82624</td><td class="num">50</td><td class="num">8</td><td class="dim">0.52</td></tr>
                <tr><td><span class="rk">7</span></td><td class="model">Octen/Octen-Embedding-8B</td><td class="metric" data-v="0.91484"><span class="v">0.91484</span><span class="bar"><i></i></span></td><td class="num">0.89263</td><td class="num">0.81285</td><td class="num">50</td><td class="num">8</td><td class="dim">0.38</td></tr>
                <tr><td><span class="rk">8</span></td><td class="model">microsoft/harrier-oss-v1-27b</td><td class="metric" data-v="0.91351"><span class="v">0.91351</span><span class="bar"><i></i></span></td><td class="num">0.89578</td><td class="num">0.81882</td><td class="num">50</td><td class="num">8</td><td class="dim">Désactivé / ≤0.50</td></tr>
                <tr><td><span class="rk">9</span></td><td class="model">tencent/WeMM-Embedding-9B</td><td class="metric" data-v="0.91289"><span class="v">0.91289</span><span class="bar"><i></i></span></td><td class="num">0.89092</td><td class="num">0.80677</td><td class="num">50</td><td class="num">8</td><td class="dim">0.41</td></tr>
                <tr><td><span class="rk">10</span></td><td class="model">tencent/WeMM-Embedding-4B</td><td class="metric" data-v="0.91271"><span class="v">0.91271</span><span class="bar"><i></i></span></td><td class="num">0.88344</td><td class="num">0.80074</td><td class="num">50</td><td class="num">8</td><td class="dim">0.41</td></tr>
                <tr><td><span class="rk">11</span></td><td class="model">infly/inf-retriever-v1-1.5b</td><td class="metric" data-v="0.91175"><span class="v">0.91175</span><span class="bar"><i></i></span></td><td class="num">0.88785</td><td class="num">0.81424</td><td class="num">50</td><td class="num">8</td><td class="dim">Désactivé / ≤0.60</td></tr>
                <tr><td><span class="rk">12</span></td><td class="model">Alibaba-NLP/gte-Qwen2-7B-instruct</td><td class="metric" data-v="0.90712"><span class="v">0.90712</span><span class="bar"><i></i></span></td><td class="num">0.87931</td><td class="num">0.80102</td><td class="num">50</td><td class="num">8–10</td><td class="dim">0.44</td></tr>
                <tr><td><span class="rk">13</span></td><td class="model">Qwen/Qwen3-Embedding-4B</td><td class="metric" data-v="0.90702"><span class="v">0.90702</span><span class="bar"><i></i></span></td><td class="num">0.88952</td><td class="num">0.81706</td><td class="num">50</td><td class="num">8</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk">14</span></td><td class="model">google/embeddinggemma-300m</td><td class="metric" data-v="0.90589"><span class="v">0.90589</span><span class="bar"><i></i></span></td><td class="num">0.88321</td><td class="num">0.81084</td><td class="num">50</td><td class="num">8</td><td class="dim">0.37</td></tr>
                <tr><td><span class="rk">15</span></td><td class="model">codefuse-ai/F2LLM-v2-8B</td><td class="metric" data-v="0.90563"><span class="v">0.90563</span><span class="bar"><i></i></span></td><td class="num">0.88692</td><td class="num">0.79745</td><td class="num">50</td><td class="num">10</td><td class="dim">0.26</td></tr>
                <tr><td><span class="rk">16</span></td><td class="model">microsoft/harrier-oss-v1-0.6b</td><td class="metric" data-v="0.89011"><span class="v">0.89011</span><span class="bar"><i></i></span></td><td class="num">0.86811</td><td class="num">0.78097</td><td class="num">100</td><td class="num">10</td><td class="dim">0.49</td></tr>
                <tr><td><span class="rk">17</span></td><td class="model">BAAI/bge-m3</td><td class="metric" data-v="0.88338"><span class="v">0.88338</span><span class="bar"><i></i></span></td><td class="num">0.85892</td><td class="num">0.77859</td><td class="num">100</td><td class="num">10</td><td class="dim">0.47</td></tr>
                <tr><td><span class="rk">18</span></td><td class="model">Linq-AI-Research/Linq-Embed-Mistral</td><td class="metric" data-v="0.87430"><span class="v">0.87430</span><span class="bar"><i></i></span></td><td class="num">0.84657</td><td class="num">0.75117</td><td class="num">100</td><td class="num">10</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk">19</span></td><td class="model">jinaai/jina-embeddings-v5-text-small</td><td class="metric" data-v="0.86547"><span class="v">0.86547</span><span class="bar"><i></i></span></td><td class="num">0.84293</td><td class="num">0.76437</td><td class="num">100</td><td class="num">10</td><td class="dim">0.40</td></tr>
                <tr><td><span class="rk">20</span></td><td class="model">intfloat/multilingual-e5-large-instruct</td><td class="metric" data-v="0.83219"><span class="v">0.83219</span><span class="bar"><i></i></span></td><td class="num">0.80373</td><td class="num">0.71529</td><td class="num">100</td><td class="num">10</td><td class="dim">Désactivé</td></tr>
              </tbody>
            </table>
          </div>

          <div class="note">
            <strong>Recommandations</strong>
            <ul>
              <li><strong>nvidia/Nemotron-3-Embed-8B-BF16</strong> — meilleure couverture de rappel, utilisable en recherche directe ou avant rerank.</li>
              <li><strong>tencent/KaLM-Embedding-Gemma3-12B-2511</strong> — couverture proche ; retrieve 50 puis rerank.</li>
            </ul>
          </div>
        </div>
      </div>
    </div>

    <!-- 2.2 -->
    <div class="panel" id="embed-only" data-group="embed" hidden>
      <div class="card">
        <div class="card-head">
          <h3>Classement du rappel</h3>
          <span class="tag key">Tri : NDCG@10</span>
          <span class="tag">Cas : top-k vecteur envoyé directement au LLM, sans rerank</span>
        </div>
        <div class="card-body">

          <div class="scroll" style="margin-top: 0">
            <table>
              <thead><tr>
                <th class="rank">#</th><th>Modèle</th>
                <th class="num metric">NDCG@10</th><th class="num">Recall@10</th><th class="num">P@1</th>
                <th class="num">embedding_top_k</th><th>vector_threshold</th>
              </tr></thead>
              <tbody data-bar-col="2">
                <tr class="lead-row"><td><span class="rk top">1</span></td><td class="model">nvidia/Nemotron-3-Embed-8B-BF16</td><td class="metric" data-v="0.80114"><span class="v">0.80114</span><span class="bar"><i></i></span></td><td class="num">0.85027</td><td class="num">0.76872</td><td class="num">5–8</td><td class="dim">0.27</td></tr>
                <tr class="lead-row"><td><span class="rk top2">2</span></td><td class="model">nvidia/llama-embed-nemotron-8b</td><td class="metric" data-v="0.77419"><span class="v">0.77419</span><span class="bar"><i></i></span></td><td class="num">0.83465</td><td class="num">0.73281</td><td class="num">5–8</td><td class="dim">0.28</td></tr>
                <tr><td><span class="rk top2">3</span></td><td class="model">BAAI/bge-multilingual-gemma2</td><td class="metric" data-v="0.77355"><span class="v">0.77355</span><span class="bar"><i></i></span></td><td class="num">0.83392</td><td class="num">0.72855</td><td class="num">5–8</td><td class="dim">0.25</td></tr>
                <tr><td><span class="rk">4</span></td><td class="model">infly/inf-retriever-v1</td><td class="metric" data-v="0.76031"><span class="v">0.76031</span><span class="bar"><i></i></span></td><td class="num">0.82624</td><td class="num">0.71333</td><td class="num">8</td><td class="dim">0.52</td></tr>
                <tr><td><span class="rk">5</span></td><td class="model">microsoft/harrier-oss-v1-27b</td><td class="metric" data-v="0.75208"><span class="v">0.75208</span><span class="bar"><i></i></span></td><td class="num">0.81882</td><td class="num">0.70907</td><td class="num">8</td><td class="dim">Désactivé / ≤0.50</td></tr>
                <tr><td><span class="rk">6</span></td><td class="model">tencent/KaLM-Embedding-Gemma3-12B-2511</td><td class="metric" data-v="0.75097"><span class="v">0.75097</span><span class="bar"><i></i></span></td><td class="num">0.82704</td><td class="num">0.69324</td><td class="num">8</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk">7</span></td><td class="model">Qwen/Qwen3-Embedding-4B</td><td class="metric" data-v="0.75008"><span class="v">0.75008</span><span class="bar"><i></i></span></td><td class="num">0.81706</td><td class="num">0.70481</td><td class="num">8</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk">8</span></td><td class="model">google/embeddinggemma-300m</td><td class="metric" data-v="0.75005"><span class="v">0.75005</span><span class="bar"><i></i></span></td><td class="num">0.81084</td><td class="num">0.70724</td><td class="num">8</td><td class="dim">0.37</td></tr>
                <tr><td><span class="rk">9</span></td><td class="model">Octen/Octen-Embedding-8B</td><td class="metric" data-v="0.74746"><span class="v">0.74746</span><span class="bar"><i></i></span></td><td class="num">0.81285</td><td class="num">0.70542</td><td class="num">8</td><td class="dim">0.38</td></tr>
                <tr><td><span class="rk">10</span></td><td class="model">infly/inf-retriever-v1-1.5b</td><td class="metric" data-v="0.74626"><span class="v">0.74626</span><span class="bar"><i></i></span></td><td class="num">0.81424</td><td class="num">0.69629</td><td class="num">8</td><td class="dim">Désactivé / ≤0.60</td></tr>
                <tr><td><span class="rk">11</span></td><td class="model">Qwen/Qwen3-Embedding-8B</td><td class="metric" data-v="0.74496"><span class="v">0.74496</span><span class="bar"><i></i></span></td><td class="num">0.81379</td><td class="num">0.69324</td><td class="num">8–10</td><td class="dim">0.44</td></tr>
                <tr><td><span class="rk">12</span></td><td class="model">tencent/WeMM-Embedding-9B</td><td class="metric" data-v="0.73072"><span class="v">0.73072</span><span class="bar"><i></i></span></td><td class="num">0.80677</td><td class="num">0.67438</td><td class="num">10</td><td class="dim">0.41</td></tr>
                <tr><td><span class="rk">13</span></td><td class="model">tencent/WeMM-Embedding-4B</td><td class="metric" data-v="0.72771"><span class="v">0.72771</span><span class="bar"><i></i></span></td><td class="num">0.80074</td><td class="num">0.67498</td><td class="num">10</td><td class="dim">0.41</td></tr>
                <tr><td><span class="rk">14</span></td><td class="model">Alibaba-NLP/gte-Qwen2-7B-instruct</td><td class="metric" data-v="0.72140"><span class="v">0.72140</span><span class="bar"><i></i></span></td><td class="num">0.80102</td><td class="num">0.66951</td><td class="num">10</td><td class="dim">0.44</td></tr>
                <tr><td><span class="rk">15</span></td><td class="model">codefuse-ai/F2LLM-v2-8B</td><td class="metric" data-v="0.71855"><span class="v">0.71855</span><span class="bar"><i></i></span></td><td class="num">0.79745</td><td class="num">0.66525</td><td class="num">10</td><td class="dim">0.26</td></tr>
                <tr><td><span class="rk">16</span></td><td class="model">BAAI/bge-m3</td><td class="metric" data-v="0.70954"><span class="v">0.70954</span><span class="bar"><i></i></span></td><td class="num">0.77859</td><td class="num">0.65673</td><td class="num">10</td><td class="dim">0.47</td></tr>
                <tr><td><span class="rk">17</span></td><td class="model">microsoft/harrier-oss-v1-0.6b</td><td class="metric" data-v="0.70865"><span class="v">0.70865</span><span class="bar"><i></i></span></td><td class="num">0.78097</td><td class="num">0.65307</td><td class="num">10</td><td class="dim">0.49</td></tr>
                <tr><td><span class="rk">18</span></td><td class="model">jinaai/jina-embeddings-v5-text-small</td><td class="metric" data-v="0.69806"><span class="v">0.69806</span><span class="bar"><i></i></span></td><td class="num">0.76437</td><td class="num">0.64820</td><td class="num">10</td><td class="dim">0.40</td></tr>
                <tr><td><span class="rk">19</span></td><td class="model">Linq-AI-Research/Linq-Embed-Mistral</td><td class="metric" data-v="0.66628"><span class="v">0.66628</span><span class="bar"><i></i></span></td><td class="num">0.75117</td><td class="num">0.60316</td><td class="num">10</td><td class="dim">0.45</td></tr>
                <tr><td><span class="rk">20</span></td><td class="model">intfloat/multilingual-e5-large-instruct</td><td class="metric" data-v="0.63496"><span class="v">0.63496</span><span class="bar"><i></i></span></td><td class="num">0.71529</td><td class="num">0.57091</td><td class="num">10</td><td class="dim">Désactivé</td></tr>
              </tbody>
            </table>
          </div>

          <div class="note">
            <strong>Recommandations</strong>
            <ul>
              <li><strong>nvidia/Nemotron-3-Embed-8B-BF16</strong> — meilleure qualité en tête ; top 5–8 vers le LLM.</li>
              <li><strong>google/embeddinggemma-300m</strong> si ressources limitées — 300M param., NDCG@10 proche de Qwen3-4B.</li>
            </ul>
          </div>
        </div>
      </div>
    </div>


  </section>

  <!-- ================= 3. Rerank ================= -->
  <section id="rerank">
    <div class="sec-head">
      <span class="sec-idx">03</span>
      <h2>Rerank</h2>
      <span class="sec-sub">100 candidats du rappel vectoriel fixe — comparaison des modèles de rerank</span>
    </div>
    <div class="card" style="margin-top: 22px">
      <div class="card-head">
        <h3>Modèles de rerank</h3>
        <span class="tag key">Tri : NDCG@10</span>
      </div>
      <div class="card-body">
        <div class="scroll">
          <table>
            <thead><tr>
              <th class="rank">#</th><th>Modèle</th>
              <th class="num metric">NDCG@10</th><th class="num">P@1</th><th class="num">MRR@10</th><th class="num">Recall@10</th>
            </tr></thead>
            <tbody data-bar-col="2">
              <tr class="lead-row"><td><span class="rk top">1</span></td><td class="model">Qwen/Qwen3-Reranker-8B</td><td class="metric" data-v="0.83609"><span class="v">0.83609</span><span class="bar"><i></i></span></td><td class="num">0.81984</td><td class="num">0.87762</td><td class="num">0.87138</td></tr>
              <tr class="lead-row"><td><span class="rk top2">2</span></td><td class="model">jinaai/jina-reranker-v3.5</td><td class="metric" data-v="0.83271"><span class="v">0.83271</span><span class="bar"><i></i></span></td><td class="num">0.83019</td><td class="num">0.87968</td><td class="num">0.85638</td></tr>
              <tr><td><span class="rk top2">3</span></td><td class="model">nvidia/llama-nemotron-rerank-1b-v2</td><td class="metric" data-v="0.82449"><span class="v">0.82449</span><span class="bar"><i></i></span></td><td class="num">0.81010</td><td class="num">0.87286</td><td class="num">0.86411</td></tr>
              <tr><td><span class="rk">4</span></td><td class="model">BAAI/bge-reranker-v2-gemma</td><td class="metric" data-v="0.81764"><span class="v">0.81764</span><span class="bar"><i></i></span></td><td class="num">0.79732</td><td class="num">0.85972</td><td class="num">0.85650</td></tr>
              <tr><td><span class="rk">5</span></td><td class="model">Qwen/Qwen3-Reranker-0.6B</td><td class="metric" data-v="0.81003"><span class="v">0.81003</span><span class="bar"><i></i></span></td><td class="num">0.78211</td><td class="num">0.84985</td><td class="num">0.85363</td></tr>
              <tr><td><span class="rk">6</span></td><td class="model">BAAI/bge-reranker-v2-m3</td><td class="metric" data-v="0.80751"><span class="v">0.80751</span><span class="bar"><i></i></span></td><td class="num">0.79245</td><td class="num">0.84903</td><td class="num">0.84452</td></tr>
              <tr><td><span class="rk">7</span></td><td class="model">mixedbread-ai/mxbai-rerank-base-v2</td><td class="metric" data-v="0.80574"><span class="v">0.80574</span><span class="bar"><i></i></span></td><td class="num">0.78515</td><td class="num">0.84358</td><td class="num">0.84680</td></tr>
              <tr><td><span class="rk">8</span></td><td class="model">zeroentropy/zerank-2-reranker</td><td class="metric" data-v="0.79841"><span class="v">0.79841</span><span class="bar"><i></i></span></td><td class="num">0.77115</td><td class="num">0.83475</td><td class="num">0.84777</td></tr>
              <tr><td><span class="rk">9</span></td><td class="model">Alibaba-NLP/gte-multilingual-reranker-base</td><td class="metric" data-v="0.78978"><span class="v">0.78978</span><span class="bar"><i></i></span></td><td class="num">0.76019</td><td class="num">0.82483</td><td class="num">0.83848</td></tr>
              <tr><td><span class="rk">10</span></td><td class="model">jinaai/jina-reranker-v2-base-multilingual</td><td class="metric" data-v="0.78093"><span class="v">0.78093</span><span class="bar"><i></i></span></td><td class="num">0.75593</td><td class="num">0.82146</td><td class="num">0.82864</td></tr>
              <tr><td><span class="rk">11</span></td><td class="model">Alibaba-NLP/gte-reranker-modernbert-base</td><td class="metric" data-v="0.71176"><span class="v">0.71176</span><span class="bar"><i></i></span></td><td class="num">0.66586</td><td class="num">0.74086</td><td class="num">0.77675</td></tr>
              <tr><td><span class="rk">12</span></td><td class="model">Qwen/Qwen3-Reranker-4B</td><td class="metric" data-v="0.70408"><span class="v">0.70408</span><span class="bar"><i></i></span></td><td class="num">0.64760</td><td class="num">0.73794</td><td class="num">0.77447</td></tr>
            </tbody>
          </table>
        </div>
        <div class="note">
          <strong>Recommandations</strong>
          <ul>
            <li><strong>Qwen/Qwen3-Reranker-8B</strong> — meilleure qualité de classement pour le rerank.</li>
            <li><strong>jinaai/jina-reranker-v3.5</strong> si ressources limitées — 0,6B param., NDCG proche du leader, bon P@1.</li>
          </ul>
        </div>
        <dl class="kv">
          <div><dt>Embed fixe</dt><dd><b>nvidia/Nemotron-3-Embed-8B-BF16</b></dd></div>
          <div><dt>Pool de candidats</dt><dd>Top 100 Nemotron-3-Embed</dd></div>
          <div><dt>Recall@100</dt><dd><b>0.92877</b></dd></div>
        </dl>
      </div>
    </div>
  </section>

  <!-- ================= 4. Dataset ================= -->
  <section id="dataset">
    <div class="sec-head">
      <span class="sec-idx">04</span>
      <h2>Jeu de données</h2>
      <span class="sec-sub">Types de questions et corpus</span>
    </div>
    <div class="card dataset-card" style="margin-top: 22px">
      <div class="card-body">
        <dl class="dataset-facts">
          <div class="dataset-count">
            <dt>Volume</dt>
            <dd><b>1,6K</b> paires Q/R, <b>40K</b> segments de corpus</dd>
          </div>
          <div>
            <dt>Types de questions</dt>
            <dd>
              <ul>
                <li>Compétences de base</li>
                <li>Détails précis</li>
                <li>Raisonnement multi-sauts</li>
                <li>Contre-intuitif</li>
                <li>Sans réponse</li>
                <li>Négatifs distracteurs</li>
                <li>Versions multiples</li>
                <li>Extraction structurée</li>
              </ul>
            </dd>
          </div>
          <div>
            <dt>Types de corpus</dt>
            <dd>
              <ul>
                <li>Encyclopédies</li>
                <li>Livres</li>
                <li>Actualités</li>
                <li>Vulgarisation</li>
                <li>FAQ</li>
                <li>Articles WeChat</li>
              </ul>
              <span class="dataset-more">et autres sources</span>
            </dd>
          </div>
        </dl>
        <div class="note info dataset-note">
          <strong>Données et protocole bientôt open source</strong>
          Jeu de benchmark, pipeline d’évaluation et résultats additionnels sont en cours de publication ; dépôt et liens de téléchargement seront ajoutés ici.
        </div>
      </div>
    </div>
  </section>

</main>

<footer>
  <div class="wrap foot-in">
    <span>Benchmarks GsKnora</span>
    <span>Données au 2026-10-08</span>
    <span>Moteur v0.8.0</span>
  </div>
</footer>
      </div>
  </div>
</template>

<style src="./models.css"></style>
