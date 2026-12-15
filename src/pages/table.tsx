import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/table/demos.go?raw"

export function TablePage() {
  return (
    <ComponentPage
      title="Table"
      description="A responsive table component."
      hero={{
        id: "demo",
        demo: "table/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <table className="w-[560px] text-sm">
            <thead>
              <tr className="border-b text-left font-medium">
                <th className="h-10 px-2">Invoice</th>
                <th className="h-10 px-2">Status</th>
                <th className="h-10 px-2">Method</th>
                <th className="h-10 px-2 text-right">Amount</th>
              </tr>
            </thead>
            <tbody>
              {["INV001", "INV002", "INV003"].map((id, i) => (
                <tr key={id} className="border-b">
                  <td className="p-2">{id}</td>
                  <td className="p-2">{["Paid", "Pending", "Unpaid"][i]}</td>
                  <td className="p-2">{["Credit Card", "PayPal", "Bank Transfer"][i]}</td>
                  <td className="p-2 text-right">$250.00</td>
                </tr>
              ))}
            </tbody>
          </table>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Table(c, components.TableProps{}, func() {
    components.TableHeader(c, func() {
        components.TableRow(c, func() {
            components.TableHeaderCell(c, "Invoice")
            components.TableHeaderCell(c, "Status")
        })
    })
    components.TableBody(c, func() {
        components.TableRow(c, func() {
            components.TableCell(c, "INV001")
            components.TableCell(c, "Paid")
        })
    })
})`}
      sections={[
        {
          id: "selected",
          title: "Selected",
          description: <>A chosen row fills with the muted color.</>,
          demo: "table/selected",
          source: demoSrc,
          height: 280,
          preview: (
            <table className="w-96 text-sm">
              <tbody>
                {[0, 1, 2].map((i) => (
                  <tr key={i} className={i === 1 ? "border-b bg-muted" : "border-b"}>
                    <td className="p-2">INV00{i + 1}</td>
                    <td className="p-2">Paid</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ),
        },
      ]}
      api={[
        {
          name: "Table",
          description: (
            <>
              The table scrolls across when its columns need more room. Build <code>Header</code>,{" "}
              <code>Body</code> and <code>Footer</code> inside it, and <code>Row</code> inside those.
            </>
          ),
          rows: [
            ["Width", "float32", "0 (fills)"],
            ["content", "func()", "—"],
          ],
        },
        {
          name: "Header, Body, Footer",
          description: (
            <>
              The header divides from the body with a hairline; the footer is muted with a rule above
              it.
            </>
          ),
          rows: [["content", "func()", "—"]],
        },
        {
          name: "Row, SelectedRow",
          description: (
            <>
              A row of cells, divided from the next. <code>SelectedRow</code> fills it with the muted
              color when its flag is set.
            </>
          ),
          rows: [
            ["content", "func()", "—"],
            ["selected", "bool", "false"],
          ],
        },
        {
          name: "HeaderCell, Cell, CellElement",
          description: (
            <>
              A 40 tall header cell in the medium weight, and a body cell padded 8.{" "}
              <code>CellElement</code> takes content, for a badge or a right-aligned number.
            </>
          ),
          rows: [["label", "string", "—"]],
        },
        {
          name: "Caption",
          description: <>The table's caption below it, in the muted color.</>,
          rows: [["text", "string", "—"]],
        },
      ]}
      prev={{ title: "Switch", to: "/docs/components/switch" }}
      next={{ title: "Tabs", to: "/docs/components/tabs" }}
    />
  )
}
