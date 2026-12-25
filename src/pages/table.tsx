import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/table/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["footer", "Footer"],
  ["actions", "Actions"],
  ["data-table", "Data Table"],
  ["rtl", "RTL"],
]

export function TablePage() {
  return (
    <DocsPage
      title="Table"
      description="A responsive table component."
      toc={toc}
      prev={{ title: "Switch", to: "/docs/components/switch" }}
      next={{ title: "Tabs", to: "/docs/components/tabs" }}
    >
      <Example
        id="demo"
        demo="table/demo"
        source={demoSrc}
        height={480}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`components.Table(components.TableProps{}, func() {
    components.TableHeader(func() {
        components.TableRow(func() {
            components.TableHeaderCell("Invoice")
            components.TableHeaderCell("Status")
            components.TableHeaderCell("Method")
            components.TableHeaderCell("Amount")
        })
    })
    components.TableBody(func() {
        components.TableRow(func() {
            components.TableCell("INV001")
            components.TableCell("Paid")
            components.TableCell("Credit Card")
            components.TableCell("$250.00")
        })
    })
})
components.TableCaption("A list of your recent invoices.")`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Table</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Table
├── components.TableCaption
├── components.TableHeader
│   └── components.TableRow
│       ├── components.TableHeaderCell
│       ├── components.TableHeaderCell
│       ├── components.TableHeaderCell
│       └── components.TableHeaderCell
├── components.TableBody
│   ├── components.TableRow
│   │   ├── components.TableCell
│   │   ├── components.TableCell
│   │   ├── components.TableCell
│   │   └── components.TableCell
│   └── components.TableRow
│       ├── components.TableCell
│       ├── components.TableCell
│       ├── components.TableCell
│       └── components.TableCell
└── components.TableFooter`}
      />

      <DocHeading id="footer">Footer</DocHeading>
      <p>
        Use <code>components.TableFooter</code> to add a footer to the table; a cell's{" "}
        <code>Grow(3)</code> spans three columns, as <code>colSpan={3}</code>.
      </p>
      <Example
        id="footer-example"
        demo="table/footer"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="actions">Actions</DocHeading>
      <p>
        A table showing actions for each row using a{" "}
        <code>components.DropdownMenu</code> behind a ghost icon button.
      </p>
      <Example
        id="actions-example"
        demo="table/actions"
        source={demoSrc}
        height={280}
      />

      <DocHeading id="data-table">Data Table</DocHeading>
      <p>
        You can use the <code>Table</code> functions to build more complex data tables,
        with sorting, filtering and pagination.
      </p>
      <p>
        See the <a href="/docs/components/data-table">Data Table</a> documentation for
        more information.
      </p>

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the table in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the columns lead from the right.
      </p>
      <Example
        id="rtl-example"
        demo="table/rtl"
        source={demoSrc}
        height={480}
      />
    </DocsPage>
  )
}
