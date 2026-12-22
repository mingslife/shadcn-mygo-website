import * as React from "react"
import { SaveIcon } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/tooltip/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["side", "Side"],
  ["with-keyboard-shortcut", "With Keyboard Shortcut"],
  ["disabled-button", "Disabled Button"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

// Show the complete Go file only when it contains the requested example.
function exampleSource(name: string) {
  return demoSrc.includes(`func ${name}(`) ? demoSrc : undefined
}

type Side = "top" | "bottom" | "left" | "right"

function TooltipPreview({
  label,
  content = "Add to library",
  side = "top",
  disabled = false,
  icon = false,
  shortcut = false,
}: {
  label: string
  content?: string
  side?: Side
  disabled?: boolean
  icon?: boolean
  shortcut?: boolean
}) {
  const id = React.useId()
  return (
    <span
      className="group relative inline-flex"
      tabIndex={disabled ? 0 : undefined}
      aria-describedby={disabled ? id : undefined}
    >
      <button
        type="button"
        disabled={disabled}
        aria-label={icon ? label : undefined}
        aria-describedby={disabled ? undefined : id}
        className={cn(
          "inline-flex h-8 items-center justify-center rounded-lg border bg-background px-2.5 text-sm font-medium shadow-xs",
          "hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50",
          icon && "w-8 p-0 [&_svg]:size-4"
        )}
      >
        {icon ? <SaveIcon /> : label}
      </button>
      <span
        id={id}
        role="tooltip"
        className={cn(
          "pointer-events-none absolute z-10 flex w-max items-center gap-1.5 rounded-md bg-primary px-3 py-1.5 text-xs text-primary-foreground opacity-0 shadow-md transition-opacity group-hover:opacity-100 group-focus-within:opacity-100",
          side === "top" && "bottom-full left-1/2 mb-2 -translate-x-1/2",
          side === "bottom" && "top-full left-1/2 mt-2 -translate-x-1/2",
          side === "left" && "top-1/2 right-full mr-2 -translate-y-1/2",
          side === "right" && "top-1/2 left-full ml-2 -translate-y-1/2"
        )}
      >
        {content}
        {shortcut && <kbd className="rounded bg-primary-foreground/20 px-1 font-sans text-[10px]">S</kbd>}
        <span
          className={cn(
            "absolute size-2 rotate-45 bg-primary",
            side === "top" && "-bottom-1 left-1/2 -translate-x-1/2",
            side === "bottom" && "-top-1 left-1/2 -translate-x-1/2",
            side === "left" && "top-1/2 -right-1 -translate-y-1/2",
            side === "right" && "top-1/2 -left-1 -translate-y-1/2"
          )}
        />
      </span>
    </span>
  )
}

export function TooltipPage() {
  return (
    <DocsPage
      title="Tooltip"
      description="A popup that displays information related to an element when the element receives keyboard focus or the mouse hovers over it."
      toc={toc}
      prev={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
      next={{ title: "Trace", to: "/docs/components/trace" }}
    >
      <Example id="demo" demo="tooltip/demo" source={exampleSource("Demo")} preview={<TooltipPreview label="Hover" />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`anchor := components.Button(c, "Hover", components.ButtonProps{
    Variant: components.ButtonOutline,
}).Description("Add to library")
components.Tooltip(c, anchor, "Add to library")`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Attach the tooltip content to an anchor element. Use <code>TooltipWith</code> for custom content.</p>
      <CodeBlock lang="text" code={`Tooltip
├── Anchor
└── Content`} />

      <DocHeading id="side">Side</DocHeading>
      <p>Use <code>tooltip.TooltipSide</code> to choose a physical side: <code>SideTop</code>, <code>SideBottom</code>, <code>SideLeft</code>, or <code>SideRight</code>.</p>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components/tooltip"

tooltip.TooltipSide(c, anchor, "Add to library", tooltip.SideLeft)`} />
      <Example id="side-example" demo="tooltip/sides" source={exampleSource("Sides")} preview={
        <div className="flex flex-wrap justify-center gap-2">
          {(["left", "top", "bottom", "right"] as const).map((side) => <TooltipPreview key={side} label={side[0].toUpperCase() + side.slice(1)} side={side} />)}
        </div>
      } />

      <DocHeading id="with-keyboard-shortcut">With Keyboard Shortcut</DocHeading>
      <p>Use <code>components.TooltipWith</code> for custom content such as a keyboard shortcut. Use <code>tooltip.TooltipWithSide</code> to choose its side.</p>
      <Example id="keyboard-example" demo="tooltip/keyboard" source={exampleSource("Keyboard")} preview={<TooltipPreview label="Save Changes" content="Save Changes" icon shortcut />} />

      <DocHeading id="disabled-button">Disabled Button</DocHeading>
      <p>Attach the tooltip to a wrapper around a disabled button so the wrapper can receive hover or focus.</p>
      <Example id="disabled-example" demo="tooltip/disabled" source={exampleSource("Disabled")} preview={<TooltipPreview label="Disabled" content="This feature is currently unavailable" disabled />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>components.DirectionProvider</code> with <code>components.DirectionRightToLeft</code> for right-to-left layouts. Go side options are physical; resolve inline start and end according to the current direction.</p>
      <Example id="rtl-example" demo="tooltip/rtl" source={exampleSource("RTL")} preview={
        <div dir="rtl" className="grid gap-4">
          <div className="flex flex-wrap justify-center gap-2">
            {([["يسار", "left"], ["أعلى", "top"], ["أسفل", "bottom"], ["يمين", "right"]] as const).map(([label, side]) => (
              <TooltipPreview key={side} label={label} side={side} content="إضافة إلى المكتبة" />
            ))}
          </div>
          <div className="flex flex-wrap justify-center gap-2">
            <TooltipPreview label="بداية السطر" side="right" content="إضافة إلى المكتبة" />
            <TooltipPreview label="نهاية السطر" side="left" content="إضافة إلى المكتبة" />
          </div>
        </div>
      } />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>See the <a href="https://base-ui.com/react/components/tooltip#api-reference">Base UI Tooltip API reference</a> for the upstream component.</p>
      <h3>components.Tooltip and components.TooltipWith</h3>
      <p><code>components.Tooltip(c, anchor, text)</code> attaches text to an anchor; <code>components.TooltipWith(c, anchor, content)</code> builds custom content. The default side is top, with a fallback below when needed. Give the anchor a description for assistive technology.</p>
      <h3>tooltip.TooltipSide and tooltip.TooltipWithSide</h3>
      <p><code>tooltip.TooltipSide(c, anchor, text, side)</code> attaches text on a chosen side; <code>tooltip.TooltipWithSide(c, anchor, side, content)</code> accepts custom content.</p>
      <ApiTable rows={[
        ["anchor", "ui.Element", "—"],
        ["text", "string", "—"],
        ["side", "tooltip.Side", "—"],
        ["content", "func()", "—"],
      ]} />
    </DocsPage>
  )
}