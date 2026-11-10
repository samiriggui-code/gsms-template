#!/usr/bin/env node
// Prouve sur une vraie instance le parcours d'une app branchée sur GsKnora :
//   1. crée deux bases et une clé limitée à chacune (retrieve, chat, ingest) ;
//   2. importe un document avec la clé et attend la fin de l'analyse ;
//   3. ouvre une session et pose une question sur le document ;
//   4. vérifie que la réponse contient le fait du document et cite la source ;
//   5. vérifie qu'une clé limitée à l'autre base reçoit 403 ;
//   6. vérifie que deux X-External-User-ID ont des conversations séparées.
//
// Usage (Node 18 ou plus, aucune dépendance) :
//   GSKNORA_EMAIL=... GSKNORA_PASSWORD=... node scripts/test-app-integration.mjs
//
// Variables optionnelles :
//   GSKNORA_URL              adresse du backend (défaut : http://127.0.0.1:5173). Viser le backend
//                            directement : le proxy de dev Vite change en 500 le 403 d'un envoi
//                            de fichier refusé avant la fin du téléversement.
//   GSKNORA_EMBEDDING_MODEL  nom du modèle d'embeddings (défaut : le premier qui n'est pas local)
//   GSKNORA_AGENT_ID         agent à interroger (défaut : l'agent « Réponse rapide »)
//
// Le compte doit être propriétaire de l'espace. Il faut un modèle de chat, un modèle
// d'embeddings et docreader en marche. Le test appelle ces modèles, pour un coût minime.
// Tout ce qui est créé est supprimé à la fin, et le mode d'identité de l'espace, modifié
// le temps de l'étape 6, reprend sa valeur d'origine.

import { randomBytes } from 'node:crypto'

const BASE = `${(process.env.GSKNORA_URL || 'http://127.0.0.1:5173').replace(/\/+$/, '')}/api/v1`
const POLL_DELAY_MS = 3000
const PARSE_TIMEOUT_MS = 5 * 60 * 1000
const CHAT_TIMEOUT_MS = 3 * 60 * 1000

const results = []

function check(label, ok, detail = '') {
  results.push(ok)
  console.log(`${ok ? '  OK   ' : '  ÉCHEC'} ${label}${detail ? ` : ${detail}` : ''}`)
}

function section(title) {
  console.log(`\n${title}`)
}

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

async function call(method, path, { auth = {}, json, form } = {}) {
  const headers = { ...auth }
  let body
  if (json !== undefined) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(json)
  } else if (form) {
    body = form
  }
  const res = await fetch(`${BASE}${path}`, { method, headers, body })
  const text = await res.text()
  let data = null
  try {
    data = JSON.parse(text)
  } catch {
    data = text
  }
  return { status: res.status, data }
}

async function must(method, path, options) {
  const res = await call(method, path, options)
  if (res.status < 200 || res.status >= 300) {
    throw new Error(`${method} ${path} : HTTP ${res.status} ${JSON.stringify(res.data).slice(0, 300)}`)
  }
  return res.data
}

function uploadForm(name, content) {
  const form = new FormData()
  form.append('file', new Blob([content], { type: 'text/markdown' }), name)
  return form
}

// Lit le flux SSE d'une réponse et rassemble le texte et les citations.
async function ask(sessionId, auth, payload) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), CHAT_TIMEOUT_MS)
  try {
    const res = await fetch(`${BASE}/agent-chat/${sessionId}`, {
      method: 'POST',
      headers: { ...auth, 'Content-Type': 'application/json', Accept: 'text/event-stream' },
      body: JSON.stringify(payload),
      signal: controller.signal,
    })
    if (!res.ok) throw new Error(`agent-chat : HTTP ${res.status} ${(await res.text()).slice(0, 300)}`)

    const out = { answer: '', references: [], error: '', complete: false }
    const decoder = new TextDecoder()
    let buffer = ''
    const handle = (line) => {
      if (!line.startsWith('data:')) return
      let event
      try {
        event = JSON.parse(line.slice(5).trim())
      } catch {
        return
      }
      if (event.response_type === 'answer') out.answer += event.content || ''
      if (event.response_type === 'references') out.references.push(...(event.knowledge_references || []))
      if (event.response_type === 'error') out.error = event.content || JSON.stringify(event.data || {})
      if (event.response_type === 'complete') out.complete = true
    }
    for await (const chunk of res.body) {
      buffer += decoder.decode(chunk, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop()
      lines.forEach((line) => handle(line.trimEnd()))
    }
    handle(buffer.trimEnd())
    return out
  } finally {
    clearTimeout(timer)
  }
}

async function waitForParsing(knowledgeId, auth) {
  const deadline = Date.now() + PARSE_TIMEOUT_MS
  while (Date.now() < deadline) {
    const { data } = await must('GET', `/knowledge/${knowledgeId}`, { auth })
    if (data.parse_status === 'completed') return data
    if (['failed', 'cancelled'].includes(data.parse_status)) {
      throw new Error(`analyse ${data.parse_status} : ${data.error_message || 'sans message'}`)
    }
    await delay(POLL_DELAY_MS)
  }
  throw new Error("l'analyse du document n'a pas fini à temps")
}

function pickEmbeddingModel(models) {
  const wanted = process.env.GSKNORA_EMBEDDING_MODEL
  const embeddings = models.filter((m) => m.type === 'Embedding')
  const found = wanted
    ? embeddings.find((m) => m.name === wanted)
    : embeddings.find((m) => m.source !== 'local') || embeddings[0]
  if (!found) throw new Error(`modèle d'embeddings introuvable${wanted ? ` : ${wanted}` : ''}`)
  return found
}

function pickAgent(agents) {
  const wanted = process.env.GSKNORA_AGENT_ID
  const found = wanted ? agents.find((a) => a.id === wanted) : agents.find((a) => /rapide|quick/i.test(a.name || ''))
  if (!found) throw new Error(`agent introuvable${wanted ? ` : ${wanted}` : ''}`)
  return found
}

async function main() {
  const { GSKNORA_EMAIL: email, GSKNORA_PASSWORD: password } = process.env
  if (!email || !password) {
    console.error('GSKNORA_EMAIL et GSKNORA_PASSWORD sont requis.')
    process.exit(2)
  }

  const run = randomBytes(4).toString('hex')
  const code = String(100000 + (randomBytes(3).readUIntBE(0, 3) % 900000))
  const room = `Kestrel-${run}`
  const cleanup = []

  try {
    section("Préparation")
    const login = await must('POST', '/auth/login', { json: { email, password } })
    const owner = { Authorization: `Bearer ${login.token}` }
    const tenantId = login.user?.tenant_id
    if (!tenantId) throw new Error("espace introuvable dans la réponse de connexion")

    const models = (await must('GET', '/models', { auth: owner })).data
    const embedding = pickEmbeddingModel(models)
    const chat = models.find((m) => m.type === 'KnowledgeQA')
    if (!chat) throw new Error('aucun modèle de chat configuré')
    const agent = pickAgent((await must('GET', '/agents', { auth: owner })).data)
    console.log(`  embeddings : ${embedding.name}, chat : ${chat.name}, agent : ${agent.name}`)

    section('1. Bases et clés limitées')
    const newKb = async (name) => {
      const { data } = await must('POST', '/knowledge-bases', {
        auth: owner,
        json: { name, embedding_model_id: embedding.id, summary_model_id: chat.id },
      })
      cleanup.push(() => call('DELETE', `/knowledge-bases/${data.id}`, { auth: owner }))
      return data
    }
    const newKey = async (name, kbId) => {
      const { data } = await must('POST', `/tenants/${tenantId}/api-keys`, {
        auth: owner,
        json: {
          name,
          full_access: false,
          knowledge_base_ids: [kbId],
          capabilities: ['retrieve', 'chat', 'ingest'],
          expires_at_unix: Math.floor(Date.now() / 1000) + 3600,
        },
      })
      cleanup.push(() => call('DELETE', `/tenants/${tenantId}/api-keys/${data.id}`, { auth: owner }))
      return { 'X-API-Key': data.token }
    }
    const kbA = await newKb(`test-app-a-${run}`)
    const kbB = await newKb(`test-app-b-${run}`)
    const keyA = await newKey(`test-app-a-${run}`, kbA.id)
    const keyB = await newKey(`test-app-b-${run}`, kbB.id)
    check('deux bases et deux clés créées', Boolean(kbA.id && kbB.id))

    section('2. Import du document')
    const document = `# Salles du site\n\nLe code d'accès de la salle ${room} est ${code}.\n`
    const upload = await must('POST', `/knowledge-bases/${kbA.id}/knowledge/file`, {
      auth: keyA,
      form: uploadForm(`salles-${run}.md`, document),
    })
    const knowledgeId = upload.data.id
    check('document envoyé avec la clé limitée', Boolean(knowledgeId))
    await waitForParsing(knowledgeId, keyA)
    check('analyse terminée', true)

    section('3 et 4. Question et citation de la source')
    const session = (await must('POST', '/sessions', { auth: keyA, json: { title: `test-app-${run}` } })).data
    cleanup.push(() => call('DELETE', `/sessions/${session.id}`, { auth: keyA }))
    const reply = await ask(session.id, keyA, {
      query: `Quel est le code d'accès de la salle ${room} ?`,
      knowledge_base_ids: [kbA.id],
      agent_enabled: true,
      agent_id: agent.id,
      disable_title: true,
    })
    check('réponse complète, sans erreur', reply.complete && !reply.error, reply.error)
    check('la réponse contient le fait du document', reply.answer.includes(code), reply.answer.slice(0, 160))
    check(
      'la réponse cite le document',
      reply.references.some((r) => r.knowledge_id === knowledgeId),
      `${reply.references.length} citation(s)`,
    )

    section("5. Clé limitée à l'autre base")
    const allowed = await call('GET', `/knowledge-bases/${kbA.id}`, { auth: keyA })
    check('la clé A lit la base A', allowed.status === 200, `HTTP ${allowed.status}`)
    const read = await call('GET', `/knowledge-bases/${kbA.id}`, { auth: keyB })
    check('la clé B ne lit pas la base A', read.status === 403, `HTTP ${read.status}`)
    const write = await call('POST', `/knowledge-bases/${kbA.id}/knowledge/file`, {
      auth: keyB,
      form: uploadForm(`intrus-${run}.md`, `intrus ${run}\n`),
    })
    check("la clé B n'écrit pas dans la base A", write.status === 403, `HTTP ${write.status}`)

    section('6. Conversations séparées par utilisateur')
    const principalPath = `/tenants/${tenantId}/api-principal-config`
    const before = (await must('GET', principalPath, { auth: owner })).data
    cleanup.push(() =>
      call('PUT', principalPath, {
        auth: owner,
        json: { mode: before.mode, require_direct_header: before.require_direct_header },
      }),
    )
    await must('PUT', principalPath, {
      auth: owner,
      json: { mode: 'direct_header', require_direct_header: false },
    })
    const alice = { ...keyA, 'X-External-User-ID': `alice-${run}` }
    const bob = { ...keyA, 'X-External-User-ID': `bob-${run}` }
    const aliceSession = (await must('POST', '/sessions', { auth: alice, json: { title: 'alice' } })).data
    cleanup.push(() => call('DELETE', `/sessions/${aliceSession.id}`, { auth: alice }))
    const bobSession = (await must('POST', '/sessions', { auth: bob, json: { title: 'bob' } })).data
    cleanup.push(() => call('DELETE', `/sessions/${bobSession.id}`, { auth: bob }))

    const list = (await must('GET', '/sessions?page=1&page_size=100', { auth: alice })).data || []
    check('alice voit sa conversation', list.some((s) => s.id === aliceSession.id))
    check('alice ne voit pas celle de bob', !list.some((s) => s.id === bobSession.id))
    const peek = await call('GET', `/sessions/${bobSession.id}`, { auth: alice })
    check("alice n'ouvre pas celle de bob", [403, 404].includes(peek.status), `HTTP ${peek.status}`)
  } finally {
    section('Nettoyage')
    let failed = 0
    for (const undo of cleanup.reverse()) {
      try {
        const res = await undo()
        if (res.status >= 300) {
          failed += 1
          console.log(`  à vérifier : HTTP ${res.status} ${JSON.stringify(res.data).slice(0, 200)}`)
        }
      } catch (err) {
        failed += 1
        console.log(`  à vérifier : ${err.message}`)
      }
    }
    console.log(failed ? `  ${failed} élément(s) à nettoyer à la main` : '  tout ce qui a été créé est supprimé')
  }

  const failures = results.filter((ok) => !ok).length
  console.log(`\n${results.length - failures}/${results.length} vérifications réussies`)
  process.exit(failures ? 1 : 0)
}

main().catch((err) => {
  console.error(`\nArrêt du test : ${err.message}`)
  process.exit(1)
})
