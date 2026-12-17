// Browser edition worker: runs the Go server (WebAssembly) and answers
// {id, method, url, body} messages with {id, status, body}.
// The query string (?v=...) of this worker's URL is passed on to the other
// files so a new deploy is never mixed with cached old ones.
/* global Go */
const V = self.location.search
importScripts('wasm_exec.js' + V)

const DB = 'hoopsim'
const STORE = 'saves'
const KEY = 'league'
const AUTOSAVE_MS = 3000
// POSTs that do not change the league.
const READ_ONLY = ['/api/load', '/api/trade/evaluate', '/api/trade/counter', '/api/trade/find', '/api/deal/evaluate']

function idb(fn) {
  return new Promise((resolve, reject) => {
    let open
    try { open = indexedDB.open(DB, 1) } catch (e) { reject(e); return }
    open.onupgradeneeded = () => open.result.createObjectStore(STORE)
    open.onerror = () => reject(open.error || new Error('IndexedDB is unavailable'))
    open.onsuccess = () => {
      const db = open.result
      const tx = db.transaction(STORE, 'readwrite')
      const r = fn(tx.objectStore(STORE))
      tx.oncomplete = () => { db.close(); resolve(r.result) }
      tx.onerror = tx.onabort = () => { db.close(); reject(tx.error || new Error('IndexedDB write failed')) }
    }
  })
}
const readSave = () => idb((s) => s.get(KEY))
const writeSave = (bytes) => idb((s) => s.put(bytes, KEY))

let ready = null // resolves when the game is loaded; rejects with a readable error
async function start() {
  const go = new Go()
  const url = 'hoop.wasm' + V
  let inst
  try {
    const res = await fetch(url)
    if (!res.ok) throw new Error('HTTP ' + res.status)
    try {
      inst = await WebAssembly.instantiateStreaming(res.clone(), go.importObject)
    } catch {
      inst = await WebAssembly.instantiate(await res.arrayBuffer(), go.importObject)
    }
  } catch (e) {
    throw new Error('Could not load the game engine (' + (e && e.message ? e.message : e) + '). Check your connection and reload.')
  }
  const up = new Promise((resolve) => { self.hoopReady = resolve })
  go.run(inst.instance).catch(() => {})
  await up
  try {
    const saved = await readSave()
    if (saved) self.hoopSetSave(saved)
  } catch { /* storage unavailable: the game still plays, only saving fails */ }
}

const errBody = (msg) => JSON.stringify({ error: msg })
// A crashed engine (out of memory, say) throws here; answer instead of hanging.
function run(method, url, body) {
  try {
    return self.hoopRequest(method, url, body)
  } catch {
    return { status: 500, body: errBody('The game engine stopped. Reload the page to continue from your last save.') }
  }
}

// Persists the in-memory save; returns an error message or ''.
async function persist() {
  try {
    const b = self.hoopGetSave()
    if (!b) return 'Nothing to save'
    await writeSave(b)
    return ''
  } catch (e) {
    return 'Could not save in this browser (' + (e && e.message ? e.message : e) + '). Saving may be blocked in private browsing.'
  }
}

let timer = null
let dirty = false
async function autosave() {
  clearTimeout(timer)
  timer = null
  if (!dirty) return
  dirty = false
  const r = run('POST', '/api/save', '')
  if (r.status !== 200 || await persist()) dirty = true // try again after the next change or on leaving
}

async function handle(m) {
  if (m.flush) { await autosave(); return }
  try {
    await ready
  } catch (e) {
    self.postMessage({ id: m.id, status: 500, body: errBody(e.message) })
    return
  }
  let r = run(m.method, m.url, m.body || '')
  if (m.method === 'POST' && r.status === 200) {
    if (m.url === '/api/save') {
      const err = await persist()
      if (err) r = { status: 500, body: errBody(err) }
      else { dirty = false; clearTimeout(timer); timer = null }
    } else if (!READ_ONLY.includes(m.url)) {
      dirty = true
      clearTimeout(timer)
      timer = setTimeout(autosave, AUTOSAVE_MS)
    }
  }
  self.postMessage({ id: m.id, status: r.status, body: r.body })
}

ready = start()
ready.catch(() => {}) // reported per request in handle()

// Strictly in order: each message waits for the one before it.
let chain = Promise.resolve()
self.onmessage = (e) => { chain = chain.then(() => handle(e.data)).catch(() => {}) }
