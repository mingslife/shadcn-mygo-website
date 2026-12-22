// Builds the catalog (this site's Go demo module) to WebAssembly into
// public/mygo/, with the Go runtime glue and the preview loader page.
import { execFileSync } from "node:child_process"
import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..")
const catalog = path.join(root, "catalog")
const out = path.join(root, "public/mygo")
mkdirSync(out, { recursive: true })

console.log("building catalog.wasm ...")
const wasmPath = path.join(out, "catalog.wasm")
execFileSync("go", ["build", "-o", wasmPath, "."], {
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
if (capWasmMemory(wasmPath, maxPages)) {
  new WebAssembly.Module(readFileSync(wasmPath)) // fails loudly if the patch is malformed
  console.log(`capped wasm memory at ${maxPages} pages (1 GiB)`)
}

const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim()
copyFileSync(path.join(goroot, "lib/wasm/wasm_exec.js"), path.join(out, "wasm_exec.js"))
copyFileSync(path.join(root, "web/mygo-index.html"), path.join(out, "index.html"))
copyFileSync(
  path.join(root, "node_modules/@fontsource-variable/geist/files/geist-latin-wght-normal.woff2"),
  path.join(out, "geist-latin.woff2")
)
console.log("done: public/mygo/{catalog.wasm,wasm_exec.js,index.html}")