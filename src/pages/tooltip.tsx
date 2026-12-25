import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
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

export function TooltipPage() {
  return (
    <DocsPage
      title="Tooltip"
      description="A popup that displays information related to an element when the element receives keyboard focus or the mouse hovers over it."
      toc={toc}
      prev={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
      next={{ title: "Trace", to: "/docs/components/trace" }}
    >
      <Example id="demo" demo="tooltip/demo" source={demoSrc} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`anchor := components.Button("Hover", components.ButtonProps{
    Variant: components.ButtonOutline,
}).Description("Add to library")
components.Tooltip(anchor, "Add to library")`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Attach the tooltip content to an anchor element. Use <code>TooltipWith</code> for custom content.</p>
      <CodeBlock lang="text" code={`Tooltip
├── Anchor
└── Content`} />

      <DocHeading id="side">Side</DocHeading>
      <p>Use <code>tooltip.TooltipSide</code> to choose a physical side: <code>SideTop</code>, <code>SideBottom</code>, <code>SideLeft</code>, or <code>SideRight</code>.</p>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components/tooltip"

tooltip.TooltipSide(anchor, "Add to library", tooltip.SideLeft)`} />
      <Example id="side-example" demo="tooltip/sides" source={demoSrc} />

      <DocHeading id="with-keyboard-shortcut">With Keyboard Shortcut</DocHeading>
      <p>Use <code>components.TooltipWith</code> for custom content such as a keyboard shortcut. Use <code>tooltip.TooltipWithSide</code> to choose its side.</p>
      <Example id="keyboard-example" demo="tooltip/keyboard" source={demoSrc} />

      <DocHeading id="disabled-button">Disabled Button</DocHeading>
      <p>Attach the tooltip to a wrapper around a disabled button so the wrapper can receive hover or focus.</p>
      <Example id="disabled-example" demo="tooltip/disabled" source={demoSrc} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>components.DirectionProvider</code> with <code>components.DirectionRightToLeft</code> for right-to-left layouts. Go side options are physical; resolve inline start and end according to the current direction.</p>
      <Example id="rtl-example" demo="tooltip/rtl" source={demoSrc} height={360} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>See the <a href="https://base-ui.com/react/components/tooltip#api-reference">Base UI Tooltip API reference</a> for the upstream component.</p>
      <h3>components.Tooltip and components.TooltipWith</h3>
      <p><code>components.Tooltip(anchor, text)</code> attaches text to an anchor; <code>components.TooltipWith(anchor, content)</code> builds custom content. The default side is top, with a fallback below when needed. Give the anchor a description for assistive technology.</p>
      <h3>tooltip.TooltipSide and tooltip.TooltipWithSide</h3>
      <p><code>tooltip.TooltipSide(anchor, text, side)</code> attaches text on a chosen side; <code>tooltip.TooltipWithSide(anchor, side, content)</code> accepts custom content.</p>
      <ApiTable rows={[
        ["anchor", "ui.Element", "—"],
        ["text", "string", "—"],
        ["side", "tooltip.Side", "—"],
        ["content", "func()", "—"],
      ]} />
    </DocsPage>
  )
}