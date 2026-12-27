import * as React from "react"
import { shellUrl } from "virtual:mygo-assets"

// Every demo runs a full Go WASM runtime with its own wasm32 linear memory.
// Chrome only keeps a bounded number of live wasm memories per page and does
// not return an iframe's memory when the frame is removed, so one iframe per
// example (recreated on every scroll and navigation) runs out: "Out of memory:
// Cannot allocate Wasm memory for new instance".
//
// Instead a fixed pool of iframes lives for the whole session. Each frame boots
// its Go runtime once and then switches demos in place through the catalog's
// JS bridge. The pool scrolls with the document, so frames never need to
// chase the scroll position or be reparented (which would reload them).

const MAX_RUNNERS = 6
const MESSAGE_SOURCE = "mygo-preview"

export type SlotLayout = {
  // When set, the frame renders at this viewport size and CSS-scales into the
  // element's box, as the home showcase does.
  width: number
  height: number
  scale: number
}

type Slot = {
  demo: string
  scroll: boolean
  roundBottom: boolean
  radius: string
  el: HTMLElement
  layout: SlotLayout | null
  runner: Runner | null
  waiting: boolean
  // The runner showing this slot stopped; keep the React fallback visible.
  failed: boolean
}

type Runner = {
  index: number
  frame: HTMLIFrameElement | null
  ready: boolean
  dead: boolean
  slot: Slot | null
  // The demo the iframe was last told to show (empty until first told).
  shown: string
  shownScroll: boolean
  // The demo the iframe reported as built, revealed over the fallback preview.
  built: string
}

const runners: Runner[] = Array.from({ length: MAX_RUNNERS }, (_, index) => ({
  index,
  frame: null,
  ready: false,
  dead: false,
  slot: null,
  shown: "",
  shownScroll: false,
  built: "",
}))
const waiting: Slot[] = []
let frameRequest = 0
let layer: HTMLDivElement | null = null
let observer: ResizeObserver | null = null

function send(runner: Runner, slot: Slot) {
  const target = runner.frame?.contentWindow
  if (!runner.ready || !target) return
  if (runner.shown === slot.demo && runner.shownScroll === slot.scroll) return
  if (runner.shown !== slot.demo) runner.built = ""
  target.postMessage(
    { source: MESSAGE_SOURCE, type: "demo", demo: slot.demo, scroll: slot.scroll },
    window.location.origin
  )
  runner.shown = slot.demo
  runner.shownScroll = slot.scroll
}

// The home showcase is a visual wall rather than an interactive demo, and its
// canvas sets touch-action: none, which would keep a swipe that starts on it
// from scrolling the page. On touch devices let touches pass through the frame
// to the page; other examples keep their pointer events.
const coarsePointer = typeof window !== "undefined" && window.matchMedia ? window.matchMedia("(pointer: coarse)") : null

function passesThrough(slot: Slot): boolean {
  return slot.demo === "home/showcase" && !!coarsePointer?.matches
}

function sync(runner: Runner) {
  const frame = runner.frame
  if (!frame) return
  const slot = runner.slot
  if (!slot) {
    frame.style.display = "none"
    frame.removeAttribute("title")
    return
  }
  frame.style.display = "block"
  frame.title = slot.demo
  // The frame is outside the card's clip, so match its inner corner radius.
  const radius = (slot.radius ||= slotRadius(slot))
  frame.style.borderRadius = radius
  send(runner, slot)
  const ready = runner.built === slot.demo
  frame.style.opacity = ready ? "1" : "0"
  frame.style.pointerEvents = ready && !passesThrough(slot) ? "auto" : "none"
  frame.tabIndex = ready ? 0 : -1
}

// Both rectangles move together on scroll. Read all layout before writing
// frame styles, including when a code block changes the height of the page.
function place() {
  if (!layer) return
  const origin = layer.getBoundingClientRect()
  const placements = []
  for (const runner of runners) {
    const slot = runner.slot
    const frame = runner.frame
    if (!slot || !frame) continue
    placements.push({ slot, frame, rect: slot.el.getBoundingClientRect() })
  }
  for (const { slot, frame, rect } of placements) {
    frame.style.left = `${rect.left - origin.left}px`
    frame.style.top = `${rect.top - origin.top}px`
    if (slot.layout) {
      const { width, height, scale } = slot.layout
      frame.style.width = `${width}px`
      frame.style.height = `${height}px`
      frame.style.transform = scale !== 1 ? `scale(${scale})` : ""
      frame.style.transformOrigin = "top left"
      // A pooled frame escapes the box's overflow-hidden, so crop the scaled
      // overflow as the box does (the home showcase on narrow screens).
      const overflowX = Math.max(0, width * scale - rect.width)
      const overflowY = Math.max(0, height * scale - rect.height)
      frame.style.clipPath = overflowX > 0.5 || overflowY > 0.5 ? `inset(0 ${overflowX}px ${overflowY}px 0)` : ""
    } else {
      frame.style.width = `${rect.width}px`
      frame.style.height = `${rect.height}px`
      frame.style.transform = ""
      frame.style.clipPath = ""
    }
  }
}

function schedulePlacement() {
  if (frameRequest) return
  frameRequest = requestAnimationFrame(() => {
    frameRequest = 0
    place()
  })
}

// The preview slot sits inside the example card's 1px border; a pooled frame is
// outside the card's overflow-hidden clip, so match the card's inner corner
// radius exactly (not a hardcoded value: the site's rounded-2xl is 18px, and a
// radius a few pixels off leaves a faint second arc at the corner).
function cardInnerRadius(el: HTMLElement): number {
  const card = el.closest('[data-slot="component-preview"]')
  if (!card) return 0
  const cs = getComputedStyle(card)
  const outer = parseFloat(cs.borderTopLeftRadius) || 0
  const border = parseFloat(cs.borderTopWidth) || 0
  return Math.max(0, outer - border)
}

function slotRadius(slot: Slot): string {
  const r = cardInnerRadius(slot.el)
  return slot.roundBottom ? `${r}px` : `${r}px ${r}px 0 0`
}

function attach(slot: Slot, runner: Runner) {
  slot.runner = runner
  slot.waiting = false
  runner.slot = slot
  sync(runner)
  observer?.observe(slot.el)
  schedulePlacement()
}

function drain() {
  for (const slot of [...waiting]) {
    const runner = runners.find((r) => !r.slot && !r.dead)
    if (!runner) break
    waiting.splice(waiting.indexOf(slot), 1)
    attach(slot, runner)
  }
}

function addSlot(
  demo: string,
  scroll: boolean,
  roundBottom: boolean,
  el: HTMLElement,
  layout: SlotLayout | null
) {
  const slot: Slot = { demo, scroll, roundBottom, radius: "", el, layout, runner: null, waiting: false, failed: false }
  const runner = runners.find((r) => !r.slot && !r.dead)
  if (runner) {
    attach(slot, runner)
  } else {
    slot.waiting = true
    waiting.push(slot)
  }
  return slot
}

function removeSlot(slot: Slot) {
  if (slot.waiting) {
    const i = waiting.indexOf(slot)
    if (i >= 0) waiting.splice(i, 1)
    slot.waiting = false
  }
  const runner = slot.runner
  if (runner) {
    observer?.unobserve(slot.el)
    slot.runner = null
    runner.slot = null
    sync(runner)
    drain()
  }
}

function markReady(runner: Runner) {
  if (runner.ready) return
  runner.ready = true
  if (runner.slot) send(runner, runner.slot)
}

export function usePreviewSlot(
  demo: string | undefined,
  scroll: boolean,
  roundBottom: boolean,
  elRef: React.RefObject<HTMLElement | null>,
  active: boolean,
  layout: SlotLayout | null = null
) {
  const slotRef = React.useRef<Slot | null>(null)
  React.useEffect(() => {
    if (!demo || !active) return
    const el = elRef.current
    if (!el) return
    const slot = addSlot(demo, scroll, roundBottom, el, layout)
    slotRef.current = slot
    return () => {
      slotRef.current = null
      removeSlot(slot)
    }
    // `layout` is read when the slot attaches; changes update it below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [demo, scroll, roundBottom, elRef, active])
  React.useEffect(() => {
    const slot = slotRef.current
    if (!slot || slot.layout === layout) return
    slot.layout = layout
    schedulePlacement()
  }, [layout])
}

// The persistent frame layer, mounted once beside the app's routes.
export function PreviewLayer() {
  const layerRef = React.useRef<HTMLDivElement>(null)
  // Null before build:wasm has run, when no frame is mounted at all.
  const shell = shellUrl ?? undefined
  React.useLayoutEffect(() => {
    layer = layerRef.current
    if (!layer) return
    observer = new ResizeObserver(place)
    observer.observe(layer)
    for (const { slot } of runners) {
      if (slot) observer.observe(slot.el)
    }
    window.addEventListener("resize", schedulePlacement)
    const onCoarseChange = () => {
      for (const runner of runners) sync(runner)
    }
    coarsePointer?.addEventListener("change", onCoarseChange)
    return () => {
      window.removeEventListener("resize", schedulePlacement)
      coarsePointer?.removeEventListener("change", onCoarseChange)
      observer?.disconnect()
      observer = null
      layer = null
      cancelAnimationFrame(frameRequest)
      frameRequest = 0
    }
  }, [])

  React.useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin) return
      const data = event.data as { source?: string; type?: string } | null
      if (data?.source !== MESSAGE_SOURCE) return
      const runner = runners.find((r) => r.frame?.contentWindow === event.source)
      if (!runner) return
      if (data.type === "ready" || data.type === "booted") {
        markReady(runner)
        return
      }
      if (!runner.slot) return
      if (data.type === "shown") {
        const demo = (event.data as { demo?: string }).demo
        if (demo !== runner.slot.demo) return
        runner.built = demo
        sync(runner)
        return
      }
      if (data.type === "error") {
        // A Go panic ends the runtime for good: retire the runner and let the
        // React fallback stand in rather than show the error over it.
        runner.dead = true
        const slot = runner.slot
        if (slot) {
          slot.failed = true
          removeSlot(slot)
        }
      }
    }
    window.addEventListener("message", onMessage)
    return () => window.removeEventListener("message", onMessage)
  }, [])

  return (
    <div ref={layerRef} data-slot="preview-layer" className="pointer-events-none absolute inset-0 z-20 overflow-clip">
      {shell &&
        runners.map((runner) => (
          <iframe
            key={runner.index}
            ref={(frame) => {
              runner.frame = frame
            }}
            src={shell}
            title=""
            tabIndex={-1}
            onLoad={() => markReady(runner)}
            style={{
              position: "absolute",
              display: "none",
              border: 0,
              background: "var(--background)",
              opacity: 0,
              pointerEvents: "none",
            }}
          />
        ))}
    </div>
  )
}
