// Browser edition: the Go server runs in a Web Worker; this talks to it.
type Reply = { id: number; status: number; body: string }
type Pending = { resolve: (r: Reply) => void; reject: (e: Error) => void }

let worker: Worker | null = null
let next = 0
const pending = new Map<number, Pending>()

function failAll(msg: string) {
  for (const p of pending.values()) p.reject(new Error(msg))
  pending.clear()
}

function start(): Worker {
  const w = new Worker(`${import.meta.env.BASE_URL}worker.js?v=${import.meta.env.VITE_BROWSER_VERSION ?? ''}`)
  w.onmessage = (e: MessageEvent<Reply>) => {
    const p = pending.get(e.data.id)
    pending.delete(e.data.id)
    p?.resolve(e.data)
  }
  w.onerror = () => failAll('The game engine stopped. Reload the page.')
  w.onmessageerror = () => failAll('The game engine sent an unreadable reply. Reload the page.')
  // Save a pending autosave when the page is hidden or closing.
  const flush = () => w.postMessage({ flush: true })
  document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') flush() })
  window.addEventListener('pagehide', flush)
  return w
}

export function browserRequest(method: string, url: string, body?: string): Promise<Reply> {
  worker ??= start()
  const id = ++next
  return new Promise<Reply>((resolve, reject) => {
    pending.set(id, { resolve, reject })
    worker!.postMessage({ id, method, url, body })
  })
}
