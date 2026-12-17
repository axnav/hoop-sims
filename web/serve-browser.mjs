// Tiny static server for testing web/dist-browser locally, like GitHub Pages:
// files under /hoop-sims/, 404.html (status 404) for unknown paths.
// Usage: node serve-browser.mjs [port]   (default 8097, 127.0.0.1 only)
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { dirname, extname, join, normalize } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = join(dirname(fileURLToPath(import.meta.url)), 'dist-browser')
const base = '/hoop-sims/'
const port = Number(process.argv[2]) || 8097
const types = {
  '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8',
  '.wasm': 'application/wasm', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.ico': 'image/x-icon',
}

async function send(res, status, file) {
  const body = await readFile(file)
  res.writeHead(status, { 'Content-Type': types[extname(file)] ?? 'application/octet-stream' })
  res.end(body)
}

createServer(async (req, res) => {
  const path = decodeURIComponent(new URL(req.url, 'http://x').pathname)
  try {
    if (path === '/') { res.writeHead(302, { Location: base }); res.end(); return }
    if (path.startsWith(base)) {
      const rel = normalize(path.slice(base.length) || 'index.html').replace(/^(\.\.[/\\])+/, '')
      const file = join(dir, rel.endsWith('/') ? rel + 'index.html' : rel)
      if (file.startsWith(dir)) {
        try { return await send(res, 200, file) } catch { /* fall through to 404.html */ }
      }
    }
    await send(res, 404, join(dir, '404.html'))
  } catch {
    res.writeHead(404); res.end('not found')
  }
}).listen(port, '127.0.0.1', () => console.log(`http://127.0.0.1:${port}${base}`))
