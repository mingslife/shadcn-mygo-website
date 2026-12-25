import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/pagination/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["simple", "Simple"],
  ["icons-only", "Icons Only"],
  ["link-component", "Link component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
  ["changelog", "Changelog"],
]

export function PaginationPage() {
  return (
    <DocsPage
      title="Pagination"
      description="Pagination with page navigation, next and previous links."
      toc={toc}
      prev={{ title: "Navigation Menu", to: "/docs/components/navigation-menu" }}
      next={{ title: "Popover", to: "/docs/components/popover" }}
    >
      <Example
        id="demo"
        demo="pagination/demo"
        source={demoSrc}
        height={160}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.PaginationRoot(func() {
    components.PaginationContent(func() {
        components.PaginationItem(func() {
            components.PaginationPrevious("Previous")
        })
        components.PaginationItem(func() {
            components.PaginationLink("1", components.PaginationLinkProps{})
        })
        components.PaginationItem(func() {
            components.PaginationLink("2", components.PaginationLinkProps{Active: true})
        })
        components.PaginationItem(func() {
            components.PaginationLink("3", components.PaginationLinkProps{})
        })
        components.PaginationItem(func() {
            components.PaginationEllipsis()
        })
        components.PaginationItem(func() {
            components.PaginationNext("Next")
        })
    })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Pagination</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.PaginationRoot
└── components.PaginationContent
    ├── components.PaginationItem
    │   └── components.PaginationPrevious
    ├── components.PaginationItem
    │   └── components.PaginationLink
    ├── components.PaginationItem
    │   └── components.PaginationEllipsis
    └── components.PaginationItem
        └── components.PaginationNext`}
      />

      <DocHeading id="simple">Simple</DocHeading>
      <p>A simple pagination with only page numbers.</p>
      <Example
        id="simple-example"
        demo="pagination/simple"
        source={demoSrc}
        height={160}
      />

      <DocHeading id="icons-only">Icons Only</DocHeading>
      <p>
        Use just the previous and next buttons without page numbers. This is useful for data tables with a rows per page
        selector.
      </p>
      <Example
        id="icons-only-example"
        demo="pagination/icons-only"
        source={demoSrc}
        height={320}
        // The rows-per-page popup may need to scroll: keep the wheel in the demo.
        scroll
      />

      <DocHeading id="link-component">Link component</DocHeading>
      <p>
        Set <code>Href</code> on a link to open a URL. Integrating a client-side router requires application-specific handling.
      </p>
      <CodeBlock
        lang="go"
        code={`components.PaginationLink("1", components.PaginationLinkProps{
    Href: "/invoices?page=1",
})`}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the pagination in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support. The
        chevrons mirror themselves in RTL.
      </p>
      <Example
        id="rtl-example"
        demo="pagination/rtl"
        source={demoSrc}
        height={288}

      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>PaginationRoot / PaginationContent / PaginationItem</h3>
      <p>
        <code>PaginationRoot(content func())</code> draws the centered navigation bar, <code>PaginationContent(content func())</code> the row of items, and <code>PaginationItem(content func())</code> wraps one entry.
      </p>
      <h3>PaginationLink</h3>
      <p>
        <code>PaginationLink(label string, PaginationLinkProps) ui.Element</code> draws one page link: a ghost icon
        button, outlined and marked current when <code>Active</code>.
      </p>
      <ApiTable
        rows={[
          ["label", "string", "—"],
          ["Active", "bool", "false"],
          ["Href", "string", `""`],
        ]}
      />
      <h3>PaginationPrevious / PaginationNext</h3>
      <p>
        <code>PaginationPrevious(text string)</code> and <code>PaginationNext(text string)</code> draw the step
        controls with their chevrons. An empty text uses "Previous" and "Next"; the chevrons mirror in RTL.
      </p>
      <h3>PaginationEllipsis</h3>
      <p>
        <code>PaginationEllipsis()</code> draws the dots between page links, hidden from assistive technology.
      </p>
      <h3>Pagination</h3>
      <p>
        <code>Pagination(page *ui.Signal[int], count int, PaginationProps)</code> composes the controls from a 1-based page
        signal and page count, writing the page clicked back into <code>page</code>.
      </p>
      <ApiTable
        rows={[
          ["page", "*ui.Signal[int]", "—"],
          ["count", "int", "—"],
          ["Siblings", "int", "1"],
        ]}
      />

      <DocHeading id="changelog">Changelog</DocHeading>
      <h3>RTL Support</h3>
      <p>
        The <code>text</code> argument of <code>PaginationPrevious</code> and <code>PaginationNext</code> localizes the
        step labels, and the chevrons mirror in RTL: pass the translated text and numerals inside a right-to-left{" "}
        <code>DirectionProvider</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`components.PaginationPrevious("السابق")
components.PaginationNext("التالي")`}
      />
    </DocsPage>
  )
}
