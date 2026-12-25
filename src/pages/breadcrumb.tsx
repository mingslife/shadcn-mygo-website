import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/breadcrumb/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["custom-separator", "Custom separator"],
  ["dropdown", "Dropdown"],
  ["collapsed", "Collapsed"],
  ["link-component", "Link component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function BreadcrumbPage() {
  return (
    <DocsPage
      title="Breadcrumb"
      description="Displays the path to the current resource using a hierarchy of links."
      toc={toc}
      prev={{ title: "Badge", to: "/docs/components/badge" }}
      next={{ title: "Bubble", to: "/docs/components/bubble" }}
    >
      <Example
        id="demo"
        demo="breadcrumb/demo"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"

components.Breadcrumb(components.BreadcrumbProps{Items: []components.BreadcrumbItem{
	{Label: "Home", Link: true},
	{Label: "Components", Link: true},
	{Label: "Breadcrumb"},
}}) // reports the step clicked, or -1`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a Breadcrumb:</p>
      <CodeBlock
        lang="text"
        code={`Breadcrumb
└── Items
    ├── Item (Link)
    ├── Separator
    ├── Item (Link)
    ├── Separator
    └── Item (page)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic breadcrumb with a home link and a components link.</p>
      <Example
        id="basic-example"
        demo="breadcrumb/basic"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="custom-separator">Custom separator</DocHeading>
      <p>
        Set <code>Separator</code> to a custom SVG in place of the chevron, as custom children of{" "}
        <code>BreadcrumbSeparator</code>.
      </p>
      <Example
        id="separator-example"
        demo="breadcrumb/separator"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>
        Compose an item's <code>Content</code> with a <code>DropdownMenu</code> to create a dropdown
        in the breadcrumb.
      </p>
      <Example
        id="dropdown-example"
        demo="breadcrumb/dropdown"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="collapsed">Collapsed</DocHeading>
      <p>
        Set <code>Ellipsis: true</code> on an item to show a collapsed state when the breadcrumb is
        too long, as <code>BreadcrumbEllipsis</code>.
      </p>
      <Example
        id="collapsed-example"
        demo="breadcrumb/collapsed"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="link-component">Link component</DocHeading>
      <p>
        Set <code>Href</code> on an item to open a url from your routing library, as the{" "}
        <code>render</code> prop on <code>BreadcrumbLink</code>.
      </p>
      <Example
        id="link-example"
        demo="breadcrumb/link"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        To enable RTL support, see the <a href="/docs/components/direction">direction guide</a>. The
        chevron separator mirrors itself in RTL.
      </p>
      <Example
        id="rtl-example"
        demo="breadcrumb/rtl"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Breadcrumb</h3>
      <p>
        Draws the trail and reports the step clicked, or -1. The last step is the page, drawn as
        text even when its Link is set.
      </p>
      <ApiTable
        rows={[
          ["Items", "[]Item", "—"],
          ["Separator", "*ui.SVG", "chevron (mirrored in RTL)"],
        ]}
      />
      <h3>Item</h3>
      <ApiTable
        rows={[
          ["Label", "string", "—"],
          ["Link", "bool", "false"],
          ["Ellipsis", "bool", "false"],
          ["Href", "string", '""'],
          ["Content", "func()", "nil"],
        ]}
      />
    </DocsPage>
  )
}