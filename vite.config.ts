import { readFileSync } from "node:fs"
import path from "node:path"
import react from '@vitejs/plugin-react'
import tailwindcss from "@tailwindcss/vite"
import { defineConfig, type Plugin } from 'vite'

const mygoDir = path.resolve(import.meta.dirname, "public/mygo")
const manifestPath = path.join(mygoDir, "manifest.json")

// The preview assets built by scripts/build-wasm.mjs carry content hashes in
// their names, and manifest.json names the ones this build made. Inline those
// into the bundle: GitHub Pages serves every fixed URL with
// Cache-Control: max-age=600 and offers no way to configure headers, so asking
// for the current hashed names is what makes a deploy show up at once. Only the
// root index.html is left to that cache window.
function mygoAssets(): Plugin {
  const id = "virtual:mygo-assets"
  const resolved = "\0" + id
  return {
    name: "mygo-assets",
    resolveId(source) {
      return source === id ? resolved : null
    },
    load(source) {
      if (source !== resolved) return null
      let assets: { shell?: string; wasm?: string } = {}
      try {
        assets = JSON.parse(readFileSync(manifestPath, "utf8"))
      } catch {
        // build:wasm has not run yet (a fresh checkout served by pnpm dev):
        // examples fall back to their React previews.
      }
      return [
        `export const shellUrl = ${JSON.stringify(assets.shell ?? null)}`,
        `export const wasmUrl = ${JSON.stringify(assets.wasm ?? null)}`,
      ].join("\n")
    },
    configureServer(server) {
      // Rebuilding the wasm while pnpm dev runs publishes new hashed names;
      // load them and reload the page so previews pick them up.
      server.watcher.add(mygoDir)
      const reload = (file: string) => {
        if (path.resolve(file) !== manifestPath) return
        const mod = server.moduleGraph.getModuleById(resolved)
        if (!mod) return
        server.moduleGraph.invalidateModule(mod)
        server.ws.send({ type: "full-reload" })
      }
      server.watcher.on("add", reload)
      server.watcher.on("change", reload)
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss(), mygoAssets()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src"),
      "@catalog": path.resolve(import.meta.dirname, "catalog"),
    },
  },
  server: {
    fs: { allow: [path.resolve(import.meta.dirname, "..")] },
  },
})
