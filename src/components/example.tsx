import * as React from "react"
import { CodeBlock } from "@/components/code-block"
import { useDocsTitle } from "@/components/docs-page"
import { usePreviewSlot } from "@/components/preview-pool"
import { Button } from "@/components/ui/button"
import { requiresExampleSource, resolveExampleSource } from "@/lib/example-source"
import { cn } from "@/lib/utils"
import { wasmUrl } from "virtual:mygo-assets"

// Whether the Go WASM build exists (pnpm build:wasm). Until it does, examples
// show their React preview instead of a broken iframe.
let wasmReady = false
const waiters = new Set<() => void>()
if (wasmUrl) {
  fetch(wasmUrl, { method: "HEAD" })
    .then((r) => {
      // The dev server's SPA fallback answers 200 with HTML for missing files;
      // only a real wasm response counts.
      const type = r.headers.get("content-type") ?? ""
      wasmReady = r.ok && !type.includes("text/html")
      waiters.forEach((f) => f())
    })
    .catch(() => {})
}

export function useWasmReady() {
  return React.useSyncExternalStore(
    (cb) => {
      waiters.add(cb)
      return () => waiters.delete(cb)
    },
    () => wasmReady
  )
}

// Mounts the pooled WASM frame only while the example is near the viewport and
// releases it when it scrolls away, so a long page never pins more frames than
// the screen can show.
function useNearViewport<T extends Element>(margin = "300px 0px") {
  const ref = React.useRef<T>(null)
  const [near, setNear] = React.useState(false)
  React.useEffect(() => {
    const el = ref.current
    if (!el) return
    if (typeof IntersectionObserver === "undefined") {
      setNear(true)
      return
    }
    const io = new IntersectionObserver(([entry]) => setNear(entry.isIntersecting), { rootMargin: margin })
    io.observe(el)
    return () => io.disconnect()
  }, [margin])
  return [ref, near] as const
}

// One documentation example as on ui.shadcn.com: a rounded-2xl card with the
// live preview on top and a 3-line code teaser fading into a View Code button
// below. `demo` names the Go WASM demo; `source` is its Go source; `preview`
// renders the React fallback used before the WASM build exists.
export function Example({
  id,
  demo,
  source,
  preview,
  height = 288,
  align = "center",
  scroll = false,
  className,
}: {
  id: string
  demo?: string
  source?: string
  preview?: React.ReactNode
  height?: number
  align?: "center" | "start"
  // scroll keeps the wheel inside the demo, for one whose content scrolls
  // itself; otherwise the wheel goes on to the page.
  scroll?: boolean
  className?: string
}) {
  const [codeVisible, setCodeVisible] = React.useState(false)
  const [examples, setExamples] = React.useState<Readonly<Record<string, string>>>()
  const [sourceError, setSourceError] = React.useState(false)
  const page = useDocsTitle()
  const needsExampleSource = requiresExampleSource(page, demo, source)
  React.useEffect(() => {
    if (!needsExampleSource) return
    let active = true
    import("@catalog/example-sources.json")
      .then(({ default: data }) => { if (active) setExamples(data) })
      .catch(() => { if (active) setSourceError(true) })
    return () => { active = false }
  }, [needsExampleSource])
  const displaySource = !needsExampleSource ? source : examples
    ? resolveExampleSource(page, demo, source, examples) ?? "// Example source is unavailable."
    : sourceError ? "// Example source is unavailable." : "// Loading example source..."
  const ready = useWasmReady()
  const [previewRef, nearViewport] = useNearViewport<HTMLDivElement>()
  usePreviewSlot(demo, scroll, !source, previewRef, ready && nearViewport)
  const teaser = (displaySource ?? "").split("\n").slice(0, 3).join("\n")
  return (
    <div
      id={id}
      data-slot="component-preview"
      data-not-typeset
      className={cn(
        "group relative mt-4 mb-12 flex scroll-mt-24 flex-col overflow-hidden rounded-2xl border",
        className
      )}
    >
      <div
        ref={previewRef}
        data-slot="preview"
        className={cn(
          "relative flex w-full justify-center p-10",
          align === "center" ? "items-center" : "items-start"
        )}
        style={{ height }}
      >
        {preview}
      </div>
      {source && (
        <div
          data-slot="code"
          data-code-visible={codeVisible}
          className="relative overflow-hidden [&_[data-rehype-pretty-code-figure]]:m-0! [&_[data-rehype-pretty-code-figure]]:rounded-t-none [&_[data-rehype-pretty-code-figure]]:border-t [&_[data-slot=copy-button]]:right-4 [&_pre]:max-h-72"
        >
          {codeVisible ? (
            <CodeBlock code={displaySource ?? ""} lang="go" />
          ) : (
            <div className="relative">
              <CodeBlock code={teaser} lang="go" className="[&_[data-slot=copy-button]]:hidden [&_pre]:overflow-hidden" />
              <div className="absolute inset-0 flex items-center justify-center pb-4">
                <div
                  className="absolute inset-0"
                  style={{
                    background:
                      "linear-gradient(to top, var(--color-code), color-mix(in oklab, var(--color-code) 60%, transparent), transparent)",
                  }}
                />
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="relative z-10 rounded-lg bg-background text-foreground shadow-none hover:bg-muted dark:bg-background dark:text-foreground dark:hover:bg-muted"
                  onClick={() => setCodeVisible(true)}
                >
                  View Code
                </Button>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
