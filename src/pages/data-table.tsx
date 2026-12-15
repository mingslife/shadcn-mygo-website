import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/datatable/demos.go?raw"

export function DataTablePage() {
  return (
    <ComponentPage
      title="Data Table"
      description="A table with filtering, sortable columns, row selection and paging, composed from the table pieces."
      hero={{
        id: "demo",
        demo: "datatable/demo",
        source: demoSrc,
        height: 560,
        preview: (
          <div className="w-[520px] text-sm">
            <div className="mb-3 h-8 w-60 rounded-md border px-3 py-1.5 text-muted-foreground">Filter emails…</div>
            <div className="rounded-md border">
              <div className="flex border-b px-2 py-2 font-medium">
                <span className="w-10" />
                <span className="flex-1">Status</span>
                <span className="flex-1">Email ↕</span>
                <span className="flex-1">Amount ↕</span>
              </div>
              {[
                ["Paid", "ken99@example.com", "$316.00"],
                ["Pending", "abe45@example.com", "$242.00"],
              ].map(([s, e, a]) => (
                <div key={e} className="flex border-b px-2 py-2 last:border-0">
                  <span className="w-10"><span className="block size-4 rounded-sm border" /></span>
                  <span className="flex-1"><span className="rounded-full bg-secondary px-2 py-0.5 text-xs">{s}</span></span>
                  <span className="flex-1">{e}</span>
                  <span className="flex-1">{a}</span>
                </div>
              ))}
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var sorting components.DataTableSort
// In the table's header, beside the plain cells:
components.DataTableSortHeader(c, "Email", "email", &sorting)
components.DataTableSortHeader(c, "Amount", "amount", &sorting)
// Then order the rows by sorting.Key / sorting.Desc before drawing them.`}
      api={[
        {
          name: "SortHeader",
          description: (
            <>
              A header cell button cycling its column through ascending, descending and unsorted,
              writing the sort. The cell grows as the Table&apos;s HeaderCell does.
            </>
          ),
          rows: [
            ["label", "string", "—"],
            ["key", "string", "—"],
            ["s", "*Sort", "—"],
          ],
        },
        {
          name: "Sort",
          description: (
            <>
              The ordering: the column key and its direction. The zero Sort keeps the rows as they
              come. Filtering, selection and paging compose Input, Checkbox, Select, Button and the
              Table itself, as the demo shows.
            </>
          ),
          rows: [
            ["Key", "string", '""'],
            ["Desc", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Context Menu", to: "/docs/components/context-menu" }}
      next={{ title: "Date Picker", to: "/docs/components/date-picker" }}
    />
  )
}
