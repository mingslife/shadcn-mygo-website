import * as React from "react"
import { Link } from "react-router-dom"
import { ArrowRight } from "lucide-react"
import { useWasmReady } from "@/components/example"
import { usePreviewSlot } from "@/components/preview-pool"
import { SiteHeader } from "@/components/site-header"
import { Button } from "@/components/ui/button"

export function HomePage() {
  return (
    <div data-slot="layout" className="relative z-10 flex min-h-svh flex-col bg-background">
      <SiteHeader />
      <main className="flex min-h-0 flex-1 flex-col">
        <section>
          <div className="container-wrapper">
            <div className="mx-auto flex max-w-[1400px] flex-col items-center gap-2 px-6 py-8 text-center md:py-16 lg:py-20 xl:gap-4">
              <Link
                to="/docs/components/trace"
                className="inline-flex h-5 items-center gap-1 rounded-full border border-transparent bg-muted px-2 py-0.5 text-xs font-medium transition-colors hover:bg-muted/80"
              >
                Trace, Code Block and AI Elements <ArrowRight className="size-3" />
              </Link>
              <h1 className="max-w-4xl text-3xl leading-tight font-semibold tracking-tight text-balance text-primary lg:leading-[1.1] xl:text-5xl xl:tracking-tighter">
                The Foundation for your Design System
              </h1>
              <p className="max-w-4xl text-base text-balance text-foreground sm:text-lg">
                Composable, accessible components with thoughtful defaults. Build your own
                component library with code you can customize, extend, and make your own.
              </p>
              <div className="flex w-full items-center justify-center gap-2 pt-2 **:data-[slot=button]:shadow-none">
                <Button className="h-[35px]" asChild>
                  <Link to="/docs/installation">Get Started</Link>
                </Button>
                <Button variant="secondary" asChild>
                  <Link to="/docs/components">View Components</Link>
                </Button>
              </div>
            </div>
          </div>
        </section>
        <Showcase />
      </main>
      <footer>
        <div className="container-wrapper px-4 xl:px-6">
          <div className="flex h-14 items-center justify-between">
            <div className="w-full px-1 text-center text-xs leading-loose text-muted-foreground sm:text-sm">
              Built with{" "}
              <a
                href="https://github.com/egoist/mygo"
                target="_blank"
                rel="noreferrer"
                className="font-medium underline underline-offset-4"
              >
                MyGo
              </a>
              . The source code is available on{" "}
              <a
                href="https://github.com/mingslife/shadcn-mygo"
                target="_blank"
                rel="noreferrer"
                className="font-medium underline underline-offset-4"
              >
                GitHub
              </a>
              .
            </div>
          </div>
        </div>
      </footer>
    </div>
  )
}

// Below md the wall is not reflowed to one native-size column: as on
// ui.shadcn.com's mobile home page it is the desktop wall (the 3 columns a
// 1280 DIP viewport shows), scaled down to 140% of the page width and cropped
// on the right.
const MOBILE_BREAKPOINT = 768
const MOBILE_LOGICAL_WIDTH = 1280

// The showcase reports its measured height once the first frame lays out; keep
// it so returning to the page keeps the same height until the frame reports
// again.
let cachedReported: { width: number; height: number } | null = null
const MOBILE_OVERFLOW = 1.4

// The showcase is one full-bleed MyGo canvas (catalog home/showcase): the same
// card wall as ui.shadcn.com. The canvas lays its cards out for the width it is
// given and reports its height; from md up it fills the container at native
// scale, below md it is scaled down like the site's mobile image.
function Showcase() {
  const ready = useWasmReady()
  const boxRef = React.useRef<HTMLDivElement>(null)
  const [boxWidth, setBoxWidth] = React.useState(() => document.documentElement.clientWidth)
  const [reported, setReported] = React.useState<{ width: number; height: number } | null>(() => cachedReported)

  React.useEffect(() => {
    const box = boxRef.current
    if (!box) return
    const observer = new ResizeObserver(() => setBoxWidth(box.clientWidth))
    observer.observe(box)
    setBoxWidth(box.clientWidth)
    return () => observer.disconnect()
  }, [])

  React.useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin) return
      const data = event.data as { source?: string; width?: number; height?: number } | null
      if (data?.source !== "mygo-home" || typeof data.width !== "number" || typeof data.height !== "number") return
      cachedReported = { width: data.width, height: Math.ceil(data.height) }
      setReported(cachedReported)
    }
    window.addEventListener("message", onMessage)
    return () => window.removeEventListener("message", onMessage)
  }, [])

  const mobile = boxWidth > 0 && boxWidth < MOBILE_BREAKPOINT
  const logicalWidth = mobile ? MOBILE_LOGICAL_WIDTH : Math.max(boxWidth, 1)
  const scale = mobile ? (boxWidth * MOBILE_OVERFLOW) / logicalWidth : 1
  // Roughly the wall's height at each breakpoint, so little shifts when the
  // canvas reports its measured height.
  const fallbackLogical = logicalWidth >= 1400 ? 1320 : logicalWidth >= 1024 ? 1340 : logicalWidth >= 768 ? 1390 : 1500
  const logicalHeight =
    reported && Math.abs(reported.width - logicalWidth) < 1 ? reported.height : fallbackLogical
  const height = logicalHeight * scale
  usePreviewSlot("home/showcase", false, "0", boxRef, ready, {
    width: logicalWidth,
    height: logicalHeight,
    scale,
  })
  return (
    <div className="container-wrapper flex-1 p-0">
      <div className="relative overflow-hidden bg-muted dark:bg-background">
        <div ref={boxRef} className="relative w-full overflow-hidden" style={{ height }}>
          {ready ? null : (
            <div className="flex h-full items-center justify-center px-6 text-center text-sm text-muted-foreground">
              Run <code className="mx-1 rounded bg-muted px-1 py-0.5 font-mono text-xs">pnpm build:wasm</code> to
              see the live component showcase.
            </div>
          )}
        </div>
        <div className="pointer-events-none absolute inset-x-0 bottom-0 z-30 h-48 bg-linear-to-t from-background via-muted/80 to-transparent lg:h-80 xl:h-64 dark:via-background/80" />
      </div>
    </div>
  )
}
