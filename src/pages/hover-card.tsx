import { useState } from "react"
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
    <div className="group relative">
      <Button variant="link">Hover Here</Button>
      <div className="pointer-events-none absolute top-full left-1/2 z-10 mt-1 hidden w-64 -translate-x-1/2 flex-col gap-0.5 rounded-lg bg-popover p-2.5 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 group-hover:flex group-focus-within:flex">
        <div className="font-semibold">@nextjs</div>
        <div>The React Framework – created and maintained by @vercel.</div>
        <div className="mt-1 text-xs text-muted-foreground">Joined December 2021</div>
      </div>
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const labels = {
    en: ["Left", "Top", "Bottom", "Right", "Inline Start", "Inline End"],
    ar: ["يسار", "أعلى", "أسفل", "يمين", "بداية السطر", "نهاية السطر"],
    he: ["שמאל", "למעלה", "למטה", "ימין", "תחילת השורה", "סוף השורה"],
  }[language]
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "en" | "ar" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div dir={language === "en" ? "ltr" : "rtl"} className="flex flex-1 flex-col items-center justify-center gap-4">
        {[labels.slice(0, 4), labels.slice(4)].map((row, index) => (
          <div key={index} className="flex flex-wrap justify-center gap-2">
            {row.map((label) => <Button key={label} variant="outline">{label}</Button>)}
          </div>
        ))}
      </div>
    </div>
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
open := ui.NewSignal(false)

// In the view:
anchor := components.Button("Hover Here", components.ButtonProps{Variant: components.ButtonLink})
components.HoverCard(anchor, open, components.HoverCardProps{}, func() {
    ui.Text("The React Framework – created and maintained by @vercel.")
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

components.HoverCard(anchor, open, components.HoverCardProps{
    Delay: 100 * time.Millisecond,
    CloseDelay: 200 * time.Millisecond,
}, func() {
    ui.Text("Content")
})`}
      />

      <DocHeading id="positioning">Positioning</DocHeading>
      <p>
        Set <code>Side</code> and <code>Align</code> to control placement. The card flips
        when there is not enough room.
      </p>
      <CodeBlock lang="go" code={`components.HoverCard(anchor, open, components.HoverCardProps{
    Side: components.HoverCardSideTop,
    Align: components.HoverCardAlignStart,
}, func() {
    ui.Text("Content")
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
        preview={<RTLPreview />}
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