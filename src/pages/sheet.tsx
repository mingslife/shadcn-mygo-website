import * as React from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/sheet/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["side", "Side"],
  ["no-close-button", "No Close Button"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function RTLPreview() {
  const [language, setLanguage] = React.useState("ar")
  const labels: Record<string, string> = { en: "Open", ar: "فتح", he: "פתח" }
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(e) => setLanguage(e.target.value)} className="h-9 w-36 rounded-md border bg-background px-3 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div className="flex flex-1 items-center justify-center">
        <Button variant="outline" dir={language === "en" ? "ltr" : "rtl"}>{labels[language]}</Button>
      </div>
    </div>
  )
}

export function SheetPage() {
  return (
    <DocsPage
      title="Sheet"
      description="Extends the Dialog component to display content that complements the main content of the screen."
      toc={toc}
      prev={{ title: "Separator", to: "/docs/components/separator" }}
      next={{ title: "Sidebar", to: "/docs/components/sidebar" }}
    >
      <Example id="demo" demo="sheet/demo" source={demoSrc} height={380} preview={<Button variant="outline">Open</Button>} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

trigger := components.Button(c, "Open", components.ButtonProps{Variant: components.ButtonOutline})
open := ui.Local(trigger, "open", func() bool { return false })
if trigger.Clicked() {
    *open = true
}
components.Sheet(c, open, components.SheetProps{Title: "Are you absolutely sure?"}, func() {
    components.SheetHeader(c, "Are you absolutely sure?", "This action cannot be undone.")
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use a trigger and a content builder to compose a sheet:</p>
      <CodeBlock lang="text" code={`Button (opens the sheet)
Sheet
├── SheetHeader
│   ├── Title
│   └── Description
├── Content
└── Footer`} />

      <DocHeading id="side">Side</DocHeading>
      <p>Use <code>Side</code> to choose the edge: top, right, bottom, or left.</p>
      <Example id="side-example" demo="sheet/side" source={demoSrc} height={380} scroll preview={<div className="flex flex-wrap gap-2">{["Top", "Right", "Bottom", "Left"].map((side) => <Button key={side} variant="outline">{side}</Button>)}</div>} />

      <DocHeading id="no-close-button">No Close Button</DocHeading>
      <p>Set <code>HideClose: true</code> to hide the close button.</p>
      <Example id="no-close-button-example" demo="sheet/no-close-button" source={demoSrc} height={380} preview={<Button variant="outline">Open Sheet</Button>} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left content and choose the matching sheet edge.</p>
      <Example id="rtl-example" demo="sheet/rtl" source={demoSrc} height={380} scroll preview={<RTLPreview />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p><code>components.Sheet</code> takes an open flag and <code>components.SheetProps</code>:</p>
      <ApiTable rows={[
        ["Side", "SheetSide", "SheetRight"],
        ["Size", "float32", "0 (75% width for left/right; 384 DIP height for top/bottom)"],
        ["Title", "string", '""'],
        ["HideClose", "bool", "false"],
      ]} />
      <p>Left and right sheets are capped at 384 DIP on viewports at least 640 DIP wide. All sheets are constrained to the viewport.</p>
      <p>See <a href="https://base-ui.com/react/components/dialog#api-reference">Base UI Dialog</a> for the original React API.</p>
    </DocsPage>
  )
}