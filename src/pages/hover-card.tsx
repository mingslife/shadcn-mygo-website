import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/hovercard/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["trigger-delays", "Trigger Delays"],
  ["positioning", "Positioning"],
  ["basic", "Basic"],
  ["sides", "Sides"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function BasicPreview() {
  return (
    <Button variant="link">Hover Here</Button>
  )
}

export function HoverCardPage() {
  return (
    <DocsPage
      title="Hover Card"
      description="For sighted users to preview content available behind a link."
      toc={toc}
      prev={{ title: "Field", to: "/docs/components/field" }}
      next={{ title: "Input", to: "/docs/components/input" }}
    >
      <Example
        id="demo"
        demo="hover-card/demo"
        source={demoSrc}
        height={320}
        preview={<BasicPreview />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`}
      />
      <CodeBlock
        lang="go"
        code={`// Keep open across frames.
var open bool

// In the view:
anchor := components.Button(c, "Hover Here", components.ButtonProps{Variant: components.ButtonLink})
components.HoverCard(c, anchor, &open, components.HoverCardProps{}, func() {
    ui.Text(c, "The React Framework – created and maintained by @vercel.")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass a trigger and a content function to <code>components.HoverCard</code>:</p>
      <CodeBlock
        lang="text"
        code={`components.HoverCard
├── trigger (ui.Element)
└── content (func())`}
      />

      <DocHeading id="trigger-delays">Trigger Delays</DocHeading>
      <p>
        Set <code>Delay</code> and <code>CloseDelay</code> to control when the card opens
        and closes.
      </p>
      <CodeBlock
        lang="go"
        code={`import "time"

components.HoverCard(c, anchor, &open, components.HoverCardProps{
    Delay: 100 * time.Millisecond,
    CloseDelay: 200 * time.Millisecond,
}, func() {
    ui.Text(c, "Content")
})`}
      />

      <DocHeading id="positioning">Positioning</DocHeading>
      <p>
        Set <code>Side</code> and <code>Align</code> to control placement. The card flips
        when there is not enough room.
      </p>
      <CodeBlock lang="go" code={`components.HoverCard(c, anchor, &open, components.HoverCardProps{
    Side: components.HoverCardSideTop,
    Align: components.HoverCardAlignStart,
}, func() {
    ui.Text(c, "Content")
})`} />

      <DocHeading id="basic">Basic</DocHeading>
      <Example
        id="basic-example"
        demo="hover-card/demo"
        source={demoSrc}
        height={320}
        preview={<BasicPreview />}
      />

      <DocHeading id="sides">Sides</DocHeading>
      <Example
        id="sides-example"
        demo="hover-card/sides"
        source={demoSrc}
        height={352}
        preview={<div className="flex flex-wrap justify-center gap-2">{["Left", "Top", "Bottom", "Right"].map((side) => <Button key={side} variant="outline">{side}</Button>)}</div>}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Use <code>components.DirectionProvider</code> to lay out the trigger and card content
        right to left.
      </p>
      <Example
        id="rtl-example"
        demo="hover-card/rtl"
        source={demoSrc}
        height={320}
        preview={<div dir="rtl" className="flex flex-wrap justify-center gap-2">{["يسار", "أعلى", "أسفل", "يمين"].map((side) => <Button key={side} variant="outline">{side}</Button>)}</div>}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>HoverCard</h3>
      <p>
        The card opens on hover and closes after the pointer has left both the trigger and the
        panel for <code>CloseDelay</code>. Opening and closing fade over 100 ms.
      </p>
      <ApiTable
        rows={[
          ["Width", "float32", "256"],
          ["Side", "HoverCardSide", "HoverCardSideBottom"],
          ["Align", "HoverCardAlign", "HoverCardAlignCenter"],
          ["Delay", "time.Duration", "0"],
          ["CloseDelay", "time.Duration", "300ms"],
        ]}
      />
    </DocsPage>
  )
}