import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import { positionPopover, type PopoverSide } from "@/pages/popover-position"
import demoSrc from "@catalog/popover/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["align", "Align"],
  ["with-form", "With Form"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function PreviewPanel({ side, align, rtl, width, children }: { side: PopoverSide; align: "start" | "center" | "end"; rtl: boolean; width: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  const [placement, setPlacement] = useState<{ left: number; top: number; maxWidth: number; maxHeight: number }>()
  useLayoutEffect(() => {
    const panel = ref.current
    const anchor = panel?.parentElement
    const preview = panel?.closest<HTMLElement>("[data-slot=preview]")
    if (!panel || !anchor || !preview) return
    const update = () => {
      const a = anchor.getBoundingClientRect()
      const p = panel.getBoundingClientRect()
      const b = preview.getBoundingClientRect()
      const boundary = { left: Math.max(0, b.left) + 8, top: Math.max(0, b.top) + 8, right: Math.min(window.innerWidth, b.right) - 8, bottom: Math.min(window.innerHeight, b.bottom) - 8 }
      const maxWidth = Math.max(0, boundary.right - boundary.left)
      const maxHeight = Math.max(0, boundary.bottom - boundary.top)
      const pos = positionPopover(a, { width: Math.min(p.width, maxWidth), height: Math.min(p.height, maxHeight) }, boundary, side, align, rtl)
      const next = { left: pos.left - a.left, top: pos.top - a.top, maxWidth, maxHeight }
      setPlacement((old) => old && Object.keys(next).every((key) => old[key as keyof typeof next] === next[key as keyof typeof next]) ? old : next)
    }
    update()
    const observer = new ResizeObserver(update)
    observer.observe(anchor)
    observer.observe(panel)
    observer.observe(preview)
    window.addEventListener("resize", update)
    window.addEventListener("scroll", update, true)
    return () => {
      observer.disconnect()
      window.removeEventListener("resize", update)
      window.removeEventListener("scroll", update, true)
    }
  }, [side, align, rtl])
  return <div ref={ref} role="dialog" dir={rtl ? "rtl" : "ltr"} style={{ left: placement?.left, top: placement?.top, maxWidth: placement?.maxWidth, maxHeight: placement?.maxHeight, visibility: placement ? "visible" : "hidden" }} className={`absolute z-10 overflow-auto rounded-lg bg-popover p-2.5 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 ${width}`}>{children}</div>
}

function PopoverPreview({ kind }: { kind: "demo" | "basic" | "alignments" | "form" | "rtl" }) {
  const [active, setActive] = useState<string | null>(null)
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const [values, setValues] = useState(["100%", "300px", "25px", "none"])
  const root = useRef<HTMLDivElement>(null)
  useEffect(() => {
    function dismiss(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setActive(null)
    }
    function escape(event: KeyboardEvent) {
      if (event.key === "Escape") setActive(null)
    }
    document.addEventListener("pointerdown", dismiss)
    document.addEventListener("keydown", escape)
    return () => {
      document.removeEventListener("pointerdown", dismiss)
      document.removeEventListener("keydown", escape)
    }
  }, [])
  const translations = {
    en: ["Left", "Top", "Bottom", "Right", "Inline Start", "Inline End", "Dimensions", "Set the dimensions for the layer."],
    ar: ["يسار", "أعلى", "أسفل", "يمين", "بداية السطر", "نهاية السطر", "الأبعاد", "تعيين الأبعاد للطبقة."],
    he: ["שמאל", "למעלה", "למטה", "ימין", "תחילת השורה", "סוף השורה", "מימדים", "הגדר את המימדים לשכבה."],
  }
  const text = translations[kind === "rtl" ? language : "en"]
  const rtl = kind === "rtl" && language !== "en"
  const sides: PopoverSide[] = ["left", "top", "bottom", "right", "inline-start", "inline-end"]
  function trigger(label: string, side: PopoverSide = "bottom", align: "start" | "center" | "end" = "center") {
    return (
      <div key={label} className="relative">
        <Button variant="outline" size={kind === "alignments" ? "sm" : "default"} aria-expanded={active === label} onClick={() => setActive(active === label ? null : label)}>{label}</Button>
        {active === label && (
          <PreviewPanel side={side} align={align} rtl={rtl} width={kind === "demo" ? "w-80" : kind === "form" ? "w-64" : kind === "alignments" ? "w-40" : "w-72"}>
            {kind === "alignments" ? `Aligned to ${label.toLowerCase()}` : (
              <div className="grid gap-4">
                <div className="grid gap-0.5"><div className="font-medium">{text[6]}</div><div className="text-muted-foreground">{text[7]}</div></div>
                {(kind === "demo" || kind === "form") && <div className={`grid ${kind === "demo" ? "gap-2" : "gap-4"}`}>
                  {(kind === "demo" ? [0, 1, 2, 3] : [0, 2]).map((index) => <label key={index} className={kind === "demo" ? "grid grid-cols-3 items-center gap-4" : "flex items-center gap-4"}>
                    <span className={`font-medium ${kind === "form" ? "w-1/2 shrink-0" : ""}`}>{["Width", "Max. width", "Height", "Max. height"][index]}</span>
                    <input className={`min-w-0 rounded-lg border border-input bg-transparent px-2 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50 ${kind === "demo" ? "col-span-2 h-8" : "h-9 flex-1"}`} value={values[index]} onChange={(event) => setValues(values.map((value, i) => i === index ? event.target.value : value))} />
                  </label>)}
                </div>}
              </div>
            )}
          </PreviewPanel>
        )}
      </div>
    )
  }
  if (kind === "rtl") return (
    <div ref={root} className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4"><select aria-label="Language" value={language} onChange={(event) => { setLanguage(event.target.value as "en" | "ar" | "he"); setActive(null) }} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm"><option value="en">English</option><option value="ar">Arabic (العربية)</option><option value="he">Hebrew (עברית)</option></select></div>
      <div dir={rtl ? "rtl" : "ltr"} className="flex flex-1 flex-col items-center justify-center gap-4"><div className="flex flex-wrap justify-center gap-2">{sides.slice(0, 4).map((side, i) => trigger(text[i], side))}</div><div className="flex flex-wrap justify-center gap-2">{sides.slice(4).map((side, i) => trigger(text[i + 4], side))}</div></div>
    </div>
  )
  return <div ref={root} className="flex gap-6">{kind === "alignments" ? (["Start", "Center", "End"] as const).map((label) => trigger(label, "bottom", label.toLowerCase() as "start" | "center" | "end")) : trigger(kind === "demo" ? "Open popover" : "Open Popover", "bottom", kind === "demo" ? "center" : "start")}</div>
}

export function PopoverPage() {
  return (
    <DocsPage
      title="Popover"
      description="Displays rich content in a portal, triggered by a button."
      toc={toc}
      prev={{ title: "Pagination", to: "/docs/components/pagination" }}
      next={{ title: "Progress", to: "/docs/components/progress" }}
    >
      <Example id="demo" demo="popover/demo" source={demoSrc} height={560} scroll preview={<PopoverPreview kind="demo" />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

open := ui.NewSignal(false)

trigger := components.Button("Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
components.Popover(trigger, open, components.PopoverProps{Width: 256}, func() {
    ui.Text("Dimensions")
    ui.Text("Set the dimensions for the layer.")
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass the trigger and content to <code>Popover</code>:</p>
      <CodeBlock lang="text" code={`Popover
├── trigger (ui.Element)
└── content (func())`} />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A simple popover with a header, title, and description.</p>
      <Example id="basic-example" demo="popover/basic" source={demoSrc} height={320} scroll preview={<PopoverPreview kind="basic" />} />

      <DocHeading id="align">Align</DocHeading>
      <p>Use <code>Align</code> to control the panel's alignment with its trigger.</p>
      <Example id="align-example" demo="popover/alignments" source={demoSrc} height={320} scroll preview={<PopoverPreview kind="alignments" />} />

      <DocHeading id="with-form">With Form</DocHeading>
      <p>A popover with form fields inside.</p>
      <Example id="with-form-example" demo="popover/form" source={demoSrc} height={360} scroll preview={<PopoverPreview kind="form" />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> to support right-to-left layouts.</p>
      <Example id="rtl-example" demo="popover/rtl" source={demoSrc} height={360} scroll preview={<PopoverPreview kind="rtl" />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Clicking the trigger toggles the <code>open</code> signal; clicking outside or pressing Escape closes it.</p>
      <p>Use <code>popover.Header</code>, <code>popover.Title</code>, and <code>popover.Description</code> to compose a header.</p>
      <ApiTable rows={[
        ["Width", "float32", "0 (fits content)"],
        ["Side", "popover.Side", "SideBottom"],
        ["Align", "ui.Align", "Start"],
        ["SideOffset", "float32", "4"],
        ["Radius", "float32", "0 (theme radius)"],
        ["Padding", "float32", "0 (default)"],
      ]} />
    </DocsPage>
  )
}