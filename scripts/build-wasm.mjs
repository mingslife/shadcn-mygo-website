// Builds the catalog (this site's Go demo module) to WebAssembly into
// public/mygo/, with the Go runtime glue and the preview loader page.
//
// Every file written here carries a content hash in its name. GitHub Pages
// serves the site with Cache-Control: max-age=600 and gives no way to
// configure headers, so a fixed URL keeps serving an older preview from the
// browser's or the CDN's cache for a while after a deploy. A hashed name
// changes exactly when the bytes change: a new deploy is fetched at once, and
// an unchanged wasm stays cached instead of being downloaded again on every
// commit. manifest.json tells the app which names this build made.
import { execFileSync } from "node:child_process"
import { createHash } from "node:crypto"
import { mkdirSync, readFileSync, rmSync, unlinkSync, writeFileSync } from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..")
const catalog = path.join(root, "catalog")
const out = path.join(root, "public/mygo")
// Clear the folder first: old hashed names would otherwise pile up beside the
// new ones, and a previous manifest must never point at files of a past build.
rmSync(out, { recursive: true, force: true })
mkdirSync(out, { recursive: true })

const hash = (data) => createHash("sha256").update(data).digest("hex").slice(0, 10)
const write = (name, data) => {
  writeFileSync(path.join(out, name), data)
  return `/mygo/${name}`
}

console.log("building catalog.wasm ...")
const tmpWasm = path.join(out, "catalog.wasm")
execFileSync("go", ["build", "-o", tmpWasm, "."], {
  cwd: catalog,
  env: { ...process.env, CGO_ENABLED: "0", GOOS: "js", GOARCH: "wasm" },
  stdio: "inherit",
})

// Go's wasm32 module declares no maximum on its linear memory, so the browser
// reserves the whole 4 GiB wasm32 window for every instance. Every docs preview
// is a separate Go runtime instance; after enough examples and navigations the
// browser runs out of wasm memory windows ("Out of memory: Cannot allocate Wasm
// memory for new instance"). Cap the maximum at 1 GiB, well above what a demo
// allocates, so each frame reserves far less.
const maxPages = 16384 // 16384 * 64 KiB = 1 GiB
function leb(value) {
  const bytes = []
  do {
    let byte = value & 0x7f
    value >>>= 7
    if (value !== 0) byte |= 0x80
    bytes.push(byte)
  } while (value !== 0)
  return bytes
}
function readLeb(bytes, at) {
  let result = 0
  let shift = 0
  let pos = at
  for (;;) {
    const byte = bytes[pos++]
    result |= (byte & 0x7f) << shift
    if ((byte & 0x80) === 0) return [result, pos]
    shift += 7
  }
}
function capWasmMemory(file, limitPages) {
  const input = readFileSync(file)
  const parts = [input.subarray(0, 8)]
  let changed = false
  for (let pos = 8; pos < input.length; ) {
    const id = input[pos++]
    let size
    ;[size, pos] = readLeb(input, pos)
    const end = pos + size
    if (id !== 5) {
      parts.push(Buffer.from([id]), Buffer.from(leb(size)), input.subarray(pos, end))
      pos = end
      continue
    }
    // memory section: vec(count) of limits(flags, min, [max])
    const section = []
    const count = input[pos]
    let p = pos + 1
    section.push(count)
    for (let i = 0; i < count; i++) {
      const flags = input[p++]
      let min
      ;[min, p] = readLeb(input, p)
      let max = limitPages
      if (flags & 1) {
        ;[max, p] = readLeb(input, p)
        max = Math.min(max, limitPages)
      }
      section.push(flags | 1, ...leb(min), ...leb(max))
      changed = true
    }
    parts.push(Buffer.from([id]), Buffer.from(leb(section.length)), Buffer.from(section))
    pos = end
  }
  writeFileSync(file, Buffer.concat(parts))
  return changed
}
if (capWasmMemory(tmpWasm, maxPages)) {
  new WebAssembly.Module(readFileSync(tmpWasm)) // fails loudly if the patch is malformed
  console.log(`capped wasm memory at ${maxPages} pages (1 GiB)`)
}

const wasmBytes = readFileSync(tmpWasm)
const wasmUrl = write(`catalog.${hash(wasmBytes)}.wasm`, wasmBytes)
unlinkSync(tmpWasm)

const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim()
const execBytes = readFileSync(path.join(goroot, "lib/wasm/wasm_exec.js"))
const execUrl = write(`wasm_exec.${hash(execBytes)}.js`, execBytes)
const fontBytes = readFileSync(
  path.join(root, "node_modules/@fontsource-variable/geist/files/geist-latin-wght-normal.woff2")
)
const fontUrl = write(`geist-latin.${hash(fontBytes)}.woff2`, fontBytes)

// The preview page loads its assets by literal path; point those at this
// build's hashed names, failing loudly if a path in the template was renamed.
let shell = readFileSync(path.join(root, "web/mygo-index.html"), "utf8")
for (const [from, to] of [
  ["/mygo/catalog.wasm", wasmUrl],
  ["/mygo/wasm_exec.js", execUrl],
  ["/mygo/geist-latin.woff2", fontUrl],
]) {
  if (!shell.includes(from)) throw new Error(`web/mygo-index.html no longer references ${from}`)
  shell = shell.replaceAll(from, to)
}
const shellUrl = write(`index.${hash(shell)}.html`, shell)

writeFileSync(
  path.join(out, "manifest.json"),
  JSON.stringify({ shell: shellUrl, wasm: wasmUrl }, null, 2) + "\n"
)
console.log(`done: ${wasmUrl} (${(wasmBytes.length / 1e6).toFixed(1)} MB), ${shellUrl}`)