// Builds the catalog (this site's Go demo module) to WebAssembly into
// public/mygo/, with the Go runtime glue and the preview loader page.
import { execFileSync } from "node:child_process"
import { copyFileSync, mkdirSync } from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..")
const catalog = path.join(root, "catalog")
const out = path.join(root, "public/mygo")
mkdirSync(out, { recursive: true })

console.log("building catalog.wasm ...")
execFileSync("go", ["build", "-o", path.join(out, "catalog.wasm"), "."], {
  cwd: catalog,
  env: { ...process.env, CGO_ENABLED: "0", GOOS: "js", GOARCH: "wasm" },
  stdio: "inherit",
})

const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim()
copyFileSync(path.join(goroot, "lib/wasm/wasm_exec.js"), path.join(out, "wasm_exec.js"))
copyFileSync(path.join(root, "web/mygo-index.html"), path.join(out, "index.html"))
copyFileSync(
  path.join(root, "node_modules/@fontsource-variable/geist/files/geist-latin-wght-normal.woff2"),
  path.join(out, "geist-latin.woff2")
)
console.log("done: public/mygo/{catalog.wasm,wasm_exec.js,index.html}")