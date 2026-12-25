import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/separator/demo.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["vertical", "Vertical"],
  ["menu", "Menu"],
  ["list", "List"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function SeparatorPage() {
  return (
    <DocsPage
      title="Separator"
      description="Visually or semantically separates content."
      toc={toc}
      prev={{ title: "Select", to: "/docs/components/select" }}
      next={{ title: "Sheet", to: "/docs/components/sheet" }}
    >
      <Example id="demo" demo="separator/demo" source={demoSrc} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Separator(components.SeparatorHorizontal)
components.Separator(components.SeparatorVertical)`}
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Use <code>SeparatorVertical</code> for a vertical separator.
      </p>
      <Example
        id="vertical-example"
        demo="separator/vertical"
        source={demoSrc}
      />

      <DocHeading id="menu">Menu</DocHeading>
      <p>Vertical separators between menu items with descriptions.</p>
      <Example
        id="menu-example"
        demo="separator/menu"
        source={demoSrc}
      />

      <DocHeading id="list">List</DocHeading>
      <p>Horizontal separators between list items.</p>
      <Example
        id="list-example"
        demo="separator/list"
        source={demoSrc}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the content in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example id="rtl-example" demo="separator/rtl" source={demoSrc} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Separator</h3>
      <p>
        <code>Separator(orientation) ui.Element</code> draws a 1px border-colored rule: horizontal fills the width,
        vertical stretches to the row's height.
      </p>
      <ApiTable rows={[["orientation", "SeparatorHorizontal | SeparatorVertical", "required"]]} />
    </DocsPage>
  )
}