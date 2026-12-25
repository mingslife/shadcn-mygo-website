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

export function ScrollAreaPage() {
  return (
    <DocsPage
      title="Scroll Area"
      description="Augments native scroll functionality for custom, cross-browser styling."
      toc={toc}
      prev={{ title: "Resizable", to: "/docs/components/resizable" }}
      next={{ title: "Select", to: "/docs/components/select" }}
    >
      <Example id="demo" demo="scroll-area/demo" source={demoSrc} height={384} scroll />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

components.ScrollArea(components.ScrollAreaProps{Height: 200, Width: 350}, func() {
    // Your scrollable content.
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass a content builder to <code>ScrollArea</code>. MyGo supplies the scrollbar as part of the scroll view.</p>
      <CodeBlock lang="text" code={`ScrollArea
└── content`} />

      <DocHeading id="horizontal">Horizontal</DocHeading>
      <p>Set <code>Horizontal</code> to scroll content wider than its viewport.</p>
      <Example id="horizontal-example" demo="scroll-area/horizontal" source={demoSrc} height={520} scroll />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="scroll-area/rtl" source={demoSrc} height={432} scroll />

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