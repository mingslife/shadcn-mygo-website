import { useEffect, useState } from "react"
import { createHighlighterCore, type HighlighterCore } from "shiki/core"
import { createOnigurumaEngine } from "shiki/engine/oniguruma"
import githubLight from "shiki/themes/github-light.mjs"
import githubDark from "shiki/themes/github-dark.mjs"
import go from "shiki/langs/go.mjs"
import bash from "shiki/langs/bash.mjs"
import tsx from "shiki/langs/tsx.mjs"

// Import only the wasm engine + the four grammars the docs use, not shiki's
// full bundle (every language).
type Highlighter = HighlighterCore

// One lazy highlighter for the whole site, github-light/dark dual themes as on
// ui.shadcn.com. Only the languages the docs use are loaded.
let highlighterPromise: Promise<Highlighter> | null = null

function getHighlighter() {
  highlighterPromise ??= createHighlighterCore({
    themes: [githubLight, githubDark],
    langs: [go, bash, tsx],
    engine: createOnigurumaEngine(import("shiki/wasm")),
  })
  return highlighterPromise
}

// Returns shiki HTML for the code, or null until the highlighter is ready.
export function useHighlightedCode(
  code: string,
  lang: string,
  lineNumbers: boolean
): string | null {
  const [html, setHtml] = useState<string | null>(null)

  useEffect(() => {
    let alive = true
    getHighlighter()
      .then((hl) => {
        if (!alive) return
        // "text"/"plaintext" are special shiki languages without a grammar.
        const language =
          lang === "text" || lang === "plaintext"
            ? "text"
            : hl.getLoadedLanguages().includes(lang as never)
              ? lang
              : "text"
        setHtml(
          hl.codeToHtml(code, {
            lang: language,
            themes: { light: "github-light", dark: "github-dark" },
            defaultColor: false,
            transformers: [
              {
                pre(node) {
                  node.properties["data-language"] = language
                },
                code(node) {
                  if (lineNumbers) node.properties["data-line-numbers"] = ""
                },
                line(node) {
                  node.properties["data-line"] = ""
                },
              },
            ],
          })
        )
      })
      .catch(() => {})
    return () => {
      alive = false
    }
  }, [code, lang, lineNumbers])

  return html
}
