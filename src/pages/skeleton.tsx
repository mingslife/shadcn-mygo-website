import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/skeleton/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["avatar", "Avatar"],
  ["card", "Card"],
  ["text", "Text"],
  ["form", "Form"],
  ["table", "Table"],
  ["rtl", "RTL"],
]

export function SkeletonPage() {
  return (
    <DocsPage
      title="Skeleton"
      description="Use to show a placeholder while content is loading."
      toc={toc}
      prev={{ title: "Sidebar", to: "/docs/components/sidebar" }}
      next={{ title: "Slider", to: "/docs/components/slider" }}
    >
      <Example id="demo" demo="skeleton/demo" source={demoSrc} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Skeleton().Style(s.Height(20), s.Width(100), s.Radius(999))`}
      />

      <DocHeading id="avatar">Avatar</DocHeading>
      <Example
        id="avatar-example"
        demo="skeleton/avatar"
        source={demoSrc}
      />

      <DocHeading id="card">Card</DocHeading>
      <Example
        id="card-example"
        demo="skeleton/card"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="text">Text</DocHeading>
      <Example
        id="text-example"
        demo="skeleton/text"
        source={demoSrc}
      />

      <DocHeading id="form">Form</DocHeading>
      <Example
        id="form-example"
        demo="skeleton/form"
        source={demoSrc}
      />

      <DocHeading id="table">Table</DocHeading>
      <Example
        id="table-example"
        demo="skeleton/table"
        source={demoSrc}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Choose English, Arabic, or Hebrew to preview the placeholders in the corresponding direction.
      </p>
      <Example id="rtl-example" demo="skeleton/rtl" source={demoSrc} height={352} />
    </DocsPage>
  )
}