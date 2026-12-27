/// <reference types="vite/client" />

// Content-hashed URLs of the preview assets written by scripts/build-wasm.mjs,
// or null before that script has run. See the plugin in vite.config.ts.
declare module "virtual:mygo-assets" {
  export const shellUrl: string | null
  export const wasmUrl: string | null
}
