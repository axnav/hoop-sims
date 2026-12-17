// Builds the browser edition into web/dist-browser: the Go server as
// WebAssembly, the worker, and the app. Node built-ins only.
// Env: VITE_BASE (default /hoop-sims/).
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, mkdirSync, readFileSync, rmSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const web = dirname(fileURLToPath(import.meta.url))
const root = join(web, '..')
const out = join(web, 'dist-browser')
const tmp = join(web, 'node_modules', '.browser-build')
const run = (cmd, args, opts = {}) => execFileSync(cmd, args, { stdio: 'inherit', ...opts })

mkdirSync(tmp, { recursive: true })
const wasm = join(tmp, 'hoop.wasm')
run('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', wasm, './cmd/web'], {
  cwd: root, env: { ...process.env, GOOS: 'js', GOARCH: 'wasm', CGO_ENABLED: '0' },
})
const goroot = execFileSync('go', ['env', 'GOROOT'], { cwd: root }).toString().trim()
const execJs = join(tmp, 'wasm_exec.js')
copyFileSync(join(goroot, 'lib', 'wasm', 'wasm_exec.js'), execJs)
const worker = join(web, 'browser', 'worker.js')

// The version changes whenever the wasm, worker or wasm_exec.js change.
const h = createHash('sha256')
for (const f of [wasm, worker, execJs]) h.update(readFileSync(f))
const version = h.digest('hex').slice(0, 10)

const env = {
  ...process.env,
  VITE_BROWSER: '1',
  VITE_BASE: process.env.VITE_BASE || '/hoop-sims/',
  VITE_OUTDIR: 'dist-browser',
  VITE_BROWSER_VERSION: version,
}
const bin = (n) => join(web, 'node_modules', '.bin', n)
run(bin('tsc'), ['--noEmit'], { cwd: web, env })
run(bin('vite'), ['build'], { cwd: web, env })

copyFileSync(wasm, join(out, 'hoop.wasm'))
copyFileSync(execJs, join(out, 'wasm_exec.js'))
copyFileSync(worker, join(out, 'worker.js'))
// GitHub Pages serves 404.html for unknown paths, so deep links open the app.
copyFileSync(join(out, 'index.html'), join(out, '404.html'))
rmSync(tmp, { recursive: true, force: true })
console.log(`browser edition ${version} built in ${out}`)
