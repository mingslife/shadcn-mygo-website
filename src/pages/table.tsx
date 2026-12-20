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

const invoices = [
  ["INV001", "Paid", "Credit Card", "$250.00"],
  ["INV002", "Pending", "PayPal", "$150.00"],
  ["INV003", "Unpaid", "Bank Transfer", "$350.00"],
  ["INV004", "Paid", "Credit Card", "$450.00"],
  ["INV005", "Paid", "PayPal", "$550.00"],
  ["INV006", "Pending", "Bank Transfer", "$200.00"],
  ["INV007", "Unpaid", "Credit Card", "$300.00"],
]

function InvoicesPreview({ rows = 7, rtl = false }: { rows?: number; rtl?: boolean }) {
  const t = rtl
    ? { invoice: "الفاتورة", status: "الحالة", method: "الطريقة", amount: "المبلغ", total: "المجموع", caption: "قائمة بفواتيرك الأخيرة." }
    : { invoice: "Invoice", status: "Status", method: "Method", amount: "Amount", total: "Total", caption: "A list of your recent invoices." }
  const status: Record<string, string> = rtl
    ? { Paid: "مدفوع", Pending: "قيد الانتظار", Unpaid: "غير مدفوع" }
    : { Paid: "Paid", Pending: "Pending", Unpaid: "Unpaid" }
  const method: Record<string, string> = rtl
    ? { "Credit Card": "بطاقة ائتمانية", PayPal: "PayPal", "Bank Transfer": "تحويل بنكي" }
    : { "Credit Card": "Credit Card", PayPal: "PayPal", "Bank Transfer": "Bank Transfer" }
  return (
    <div dir={rtl ? "rtl" : undefined} className="w-full max-w-xl text-sm">
      <table className="w-full">
        <thead>
          <tr className="border-b">
            <th className="h-10 w-[100px] px-2 text-start font-medium">{t.invoice}</th>
            <th className="h-10 px-2 text-start font-medium">{t.status}</th>
            <th className="h-10 px-2 text-start font-medium">{t.method}</th>
            <th className="h-10 px-2 text-end font-medium">{t.amount}</th>
          </tr>
        </thead>
        <tbody>
          {invoices.slice(0, rows).map(([id, s, m, a]) => (
            <tr key={id} className="border-b hover:bg-muted/50">
              <td className="p-2 font-medium">{id}</td>
              <td className="p-2">{status[s]}</td>
              <td className="p-2">{method[m]}</td>
              <td className="p-2 text-end">{a}</td>
            </tr>
          ))}
        </tbody>
        <tfoot>
          <tr className="bg-muted/50 font-medium">
            <td className="p-2" colSpan={3}>{t.total}</td>
            <td className="p-2 text-end">$2,500.00</td>
          </tr>
        </tfoot>
      </table>
      <p className="mt-4 text-muted-foreground">{t.caption}</p>
    </div>
  )
}

const products = [
  ["Wireless Mouse", "$29.99"],
  ["Mechanical Keyboard", "$129.99"],
  ["USB-C Hub", "$49.99"],
]

function ActionsPreview() {
  return (
    <div className="w-full max-w-xl text-sm">
      <table className="w-full">
        <thead>
          <tr className="border-b">
            <th className="h-10 px-2 text-start font-medium">Product</th>
            <th className="h-10 px-2 text-start font-medium">Price</th>
            <th className="h-10 px-2 text-end font-medium">Actions</th>
          </tr>
        </thead>
        <tbody>
          {products.map(([name, price]) => (
            <tr key={name} className="border-b hover:bg-muted/50">
              <td className="p-2 font-medium">{name}</td>
              <td className="p-2">{price}</td>
              <td className="p-2 text-end">
                <span className="inline-flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <circle cx="12" cy="12" r="1" /><circle cx="19" cy="12" r="1" /><circle cx="5" cy="12" r="1" />
                  </svg>
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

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
        preview={<InvoicesPreview />}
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
        code={`components.Table(c, components.TableProps{}, func() {
    components.TableHeader(c, func() {
        components.TableRow(c, func() {
            components.TableHeaderCell(c, "Invoice")
            components.TableHeaderCell(c, "Status")
            components.TableHeaderCell(c, "Method")
            components.TableHeaderCell(c, "Amount")
        })
    })
    components.TableBody(c, func() {
        components.TableRow(c, func() {
            components.TableCell(c, "INV001")
            components.TableCell(c, "Paid")
            components.TableCell(c, "Credit Card")
            components.TableCell(c, "$250.00")
        })
    })
})
components.TableCaption(c, "A list of your recent invoices.")`}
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
        preview={<InvoicesPreview rows={3} />}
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
        preview={<ActionsPreview />}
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
        preview={<InvoicesPreview rtl />}
      />
    </DocsPage>
  )
}
