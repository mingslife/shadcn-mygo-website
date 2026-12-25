import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["usedirection", "useDirection"],
]

export function DirectionPage() {
  return (
    <DocsPage
      title="Direction"
      description="A provider component that sets the text direction for your application."
      toc={toc}
      prev={{ title: "Dialog", to: "/docs/components/dialog" }}
      next={{ title: "Drawer", to: "/docs/components/drawer" }}
    >
      <p>
        Use <code>DirectionProvider</code> to set the direction (<code>ltr</code> or{" "}
        <code>rtl</code>) for your application or a subtree. This is essential for supporting
        right-to-left languages like Arabic, Hebrew, and Persian.
      </p>
      <p>
        The preview starts in RTL mode. Use the language selector to switch languages.
        For more examples, look for the RTL section on component pages.
      </p>
      <Example id="demo" demo="direction/demo" height={500} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.DirectionProvider(components.DirectionRightToLeft, func() {
    // Build your application content here.
})`}
      />

      <DocHeading id="usedirection">useDirection</DocHeading>
      <p>
        In MyGo, <code>components.DirectionOf()</code> returns the current direction,
        inherited from the nearest provider or the window. Use <code>components.DirectionRTL()</code>{" "}
        when you only need to know whether it is right to left.
      </p>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func currentDirection() {
    direction := "ltr"
    if components.DirectionOf() == components.DirectionRightToLeft {
        direction = "rtl"
    }
    ui.Text("Current direction: " + direction)
}`}
      />
    </DocsPage>
  )
}
