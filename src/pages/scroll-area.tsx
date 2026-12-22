import * as React from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/scrollarea/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["horizontal", "Horizontal"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const artworks = [
  ["Ornella Binni", "https://images.unsplash.com/photo-1465869185982-5a1a7522cbcb?auto=format&fit=crop&w=300&q=80"],
  ["Tom Byrom", "https://images.unsplash.com/photo-1548516173-3cabfa4607e9?auto=format&fit=crop&w=300&q=80"],
  ["Vladimir Malyavko", "https://images.unsplash.com/photo-1494337480532-3725c85fd2ab?auto=format&fit=crop&w=300&q=80"],
]

function TagsPreview({ rtl = false }: { rtl?: boolean }) {
  const [language, setLanguage] = React.useState("ar")
  const dir = rtl && language !== "en" ? "rtl" : "ltr"
  const title = rtl ? ({ ar: "العلامات", he: "תגיות", en: "Tags" } as Record<string, string>)[language] : "Tags"
  const tags = (
    <div dir={dir} className="h-72 w-48 overflow-auto rounded-md border">
      <div className="p-4">
        <h4 className="mb-4 text-sm leading-none font-medium">{title}</h4>
        {Array.from({ length: 50 }, (_, i) => (
          <React.Fragment key={i}>
            <div className="text-sm">v1.2.0-beta.{50 - i}</div>
            <div className="my-2 h-px bg-border" />
          </React.Fragment>
        ))}
      </div>
    </div>
  )
  if (!rtl) return tags
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(e) => setLanguage(e.target.value)} className="h-9 w-36 rounded-md border bg-background px-3 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div className="flex flex-1 items-center justify-center">{tags}</div>
    </div>
  )
}

function HorizontalPreview() {
  return (
    <div className="w-96 max-w-full overflow-x-auto rounded-md border">
      <div className="flex w-max gap-4 p-4">
        {artworks.map(([artist, image]) => (
          <figure key={artist} className="w-[300px] shrink-0">
            <img src={image} alt={`Photo by ${artist}`} className="aspect-[3/4] w-full rounded-md object-cover" />
            <figcaption className="pt-2 text-xs text-muted-foreground">Photo by <span className="font-semibold text-foreground">{artist}</span></figcaption>
          </figure>
        ))}
      </div>
    </div>
  )
}

export function ScrollAreaPage() {
  return (
    <DocsPage
      title="Scroll Area"
      description="Augments native scroll functionality for custom, cross-browser styling."
      toc={toc}
      prev={{ title: "Resizable", to: "/docs/components/resizable" }}
      next={{ title: "Select", to: "/docs/components/select" }}
    >
      <Example id="demo" demo="scroll-area/demo" source={demoSrc} height={384} scroll preview={<TagsPreview />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

components.ScrollArea(c, components.ScrollAreaProps{Height: 200, Width: 350}, func() {
    // Your scrollable content.
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass a content builder to <code>ScrollArea</code>. MyGo supplies the scrollbar as part of the scroll view.</p>
      <CodeBlock lang="text" code={`ScrollArea
└── content`} />

      <DocHeading id="horizontal">Horizontal</DocHeading>
      <p>Set <code>Horizontal</code> to scroll content wider than its viewport.</p>
      <Example id="horizontal-example" demo="scroll-area/horizontal" source={demoSrc} height={520} scroll preview={<HorizontalPreview />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="scroll-area/rtl" source={demoSrc} height={432} scroll preview={<TagsPreview rtl />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ScrollAreaProps</h3>
      <ApiTable rows={[
        ["Height", "float32", "0 (natural)"],
        ["Width", "float32", "0 (fills parent)"],
        ["Horizontal", "bool", "false"],
      ]} />
    </DocsPage>
  )
}