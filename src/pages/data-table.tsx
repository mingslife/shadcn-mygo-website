import { ArrowUpDown, ChevronDown, Ellipsis } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/datatable/demos.go?raw"

const features: TocItem[] = [
  ["basic-table", "Basic Table"],
  ["cell-formatting", "Cell Formatting"],
  ["row-actions", "Row Actions"],
  ["pagination", "Pagination"],
  ["sorting", "Sorting"],
  ["filtering", "Filtering"],
  ["visibility", "Visibility"],
  ["row-selection", "Row Selection"],
  ["reusable-components", "Reusable Components"],
  ["rtl", "RTL"],
]

const toc: TocItem[] = [
  ["introduction", "Introduction"],
  ["table-of-contents", "Table of Contents"],
  ["installation", "Installation"],
  ["prerequisites", "Prerequisites"],
  ...features,
]

const payments = [
  ["Success", "ناجح", "ken99@example.com", 316],
  ["Success", "ناجح", "abe45@example.com", 242],
  ["Processing", "قيد المعالجة", "monserrat44@example.com", 837],
  ["Success", "ناجح", "silas22@example.com", 874],
  ["Failed", "فشل", "carmella@example.com", 721],
] as const

function PaymentsPreview({ rtl = false, pageSize = 5 }: { rtl?: boolean; pageSize?: number }) {
  const checkbox = <span className="block size-4 rounded border border-input" />
  const currency = new Intl.NumberFormat(rtl ? "ar-SA" : "en-US", { style: "currency", currency: "USD" })
  return (
    <div dir={rtl ? "rtl" : "ltr"} className="w-full min-w-0 text-sm">
      <div className="flex items-center py-4">
        <div className="h-8 w-full max-w-sm min-w-0 truncate rounded-lg border border-input px-2.5 py-1 text-muted-foreground">
          {rtl ? "تصفية البريد الإلكتروني..." : "Filter emails..."}
        </div>
        <div className="ml-auto flex h-8 shrink-0 items-center gap-1.5 rounded-lg border bg-background px-2.5 font-medium">
          {rtl ? "الأعمدة" : "Columns"} <ChevronDown className="size-4" />
        </div>
      </div>
      <div className="overflow-x-auto rounded-md border">
        <table className="w-full text-start whitespace-nowrap">
          <thead>
            <tr className="h-10 border-b">
              <th className="w-[33px] px-2 pr-0">{checkbox}</th>
              <th className="w-[119px] px-2 text-start font-medium">{rtl ? "الحالة" : "Status"}</th>
              <th className="px-2 font-medium">
                <span className="-mx-2.5 inline-flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium">
                  {rtl ? "البريد الإلكتروني" : "Email"} <ArrowUpDown className="size-4" />
                </span>
              </th>
              <th className="w-[100px] px-2 text-right font-medium">{rtl ? "المبلغ" : "Amount"}</th>
              <th className="w-[55px]" />
            </tr>
          </thead>
          <tbody>
            {payments.slice(0, pageSize).map(([status, arabic, email, amount]) => (
              <tr key={email} className="h-10 border-b last:border-0 hover:bg-muted/50">
                <td className="px-2 pr-0">{checkbox}</td>
                <td className="px-2">{rtl ? arabic : status}</td>
                <td className="px-2"><bdi>{email}</bdi></td>
                <td className="px-2 text-right font-medium">{currency.format(amount)}</td>
                <td className="px-2"><Ellipsis className="size-4" /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="flex flex-wrap items-center gap-2 py-4">
        <span className="grow text-sm text-muted-foreground">{rtl ? "0 من 5 صف(وف) محدد." : "0 of 5 row(s) selected."}</span>
        <span className="rounded-md border px-2.5 py-1 text-xs font-medium opacity-50">{rtl ? "السابق" : "Previous"}</span>
        <span className="rounded-md border px-2.5 py-1 text-xs font-medium data-disabled:opacity-50" data-disabled={pageSize >= payments.length || undefined}>
          {rtl ? "التالي" : "Next"}
        </span>
      </div>
    </div>
  )
}

export function DataTablePage() {
  return (
    <DocsPage
      title="Data Table"
      description="Build a sortable, filterable payments table with row actions, selection, and pagination in Go."
      toc={toc}
      prev={{ title: "Context Menu", to: "/docs/components/context-menu" }}
      next={{ title: "Date Picker", to: "/docs/components/date-picker" }}
    >
      <Example id="demo" demo="datatable/demo" source={demoSrc} height={420} align="start" scroll preview={<PaymentsPreview />} />

      <DocHeading id="introduction">Introduction</DocHeading>
      <p>
        Start with <a href="/docs/components/table">Table</a> and a slice of payments.
        The components draw the controls. Your Go code decides which rows to show, in what
        order, and what happens when someone selects a payment.
      </p>
      <p>
        Try selecting a row above, then sort by <strong>Email</strong>. The checkmark
        follows the payment because selection uses its ID, not its position.
      </p>

      <DocHeading id="table-of-contents">Table of Contents</DocHeading>
      <ul>
        {features.map(([id, title]) => <li key={id}><a href={`#${id}`}>{title}</a></li>)}
      </ul>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <p>The table and its controls come from the same package. No separate table library is required.</p>
      <CodeBlock lang="go" code={`import (
    "fmt"
    "sort"
    "strings"

    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`} />

      <DocHeading id="prerequisites">Prerequisites</DocHeading>
      <p>
        Each payment needs a stable ID. Keep the amount numeric and format it only
        when drawing the cell. The sample uses whole US dollars.
      </p>
      <CodeBlock lang="go" code={`type Payment struct {
    ID, Status, Email string
    Amount int
}

var payments = []Payment{
    {"m5gr84i9", "Success", "ken99@example.com", 316},
    {"3u1reuv4", "Success", "abe45@example.com", 242},
    {"derv1ws0", "Processing", "monserrat44@example.com", 837},
    {"5kma53ae", "Success", "silas22@example.com", 874},
    {"bhqecj4p", "Failed", "carmella@example.com", 721},
}`} />

      <DocHeading id="basic-table">Basic Table</DocHeading>
      <h3>Column definitions</h3>
      <p>
        Draw the header and body cells in the same order. Use the same <code>Width</code> and{" "}
        <code>Grow</code> values in both places so the email column takes the remaining room.
      </p>
      <CodeBlock lang="go" code={`func header() {
    components.TableHeaderCell("Status").Style(s.Width(119), s.Grow(0))
    components.TableHeaderCell("Email").Style(s.Basis(0), s.Grow(1))
    components.TableHeaderCell("Amount").Style(s.Width(100), s.Grow(0))
}

func row(p Payment) {
    components.TableCell(p.Status).Style(s.Width(119), s.Grow(0))
    components.TableCell(p.Email).Style(s.Basis(0), s.Grow(1))
    components.TableCell(fmt.Sprint(p.Amount)).Style(s.Width(100), s.Grow(0))
}`} />
      <h3>Render the table</h3>
      <p>Pass the rows to a view function. Use <code>.Key</code> to keep each row&apos;s controls attached to the same payment.</p>
      <CodeBlock lang="go" code={`func basicTable(rows []Payment) {
    components.Table(components.TableProps{}, func() {
        components.TableHeader(func() {
            components.TableRow(func() { header() })
        })
        components.TableBody(func() {
            for _, p := range rows {
                components.TableRow(func() { row(p) }).Key(p.ID)
            }
        })
    })
}

// Inside your view:
// basicTable(payments)`} />

      <DocHeading id="cell-formatting">Cell Formatting</DocHeading>
      <p>
        Align the amount header to the right. Replace the plain amount cell with{" "}
        <code>TableCellElement</code> to set the weight and alignment of its text.
      </p>
      <CodeBlock lang="go" code={`// In header:
components.TableHeaderCell("Amount").Style(s.Width(100), s.Grow(0), s.Justify(s.End))

// In row:
components.TableCellElement(func() {
    ui.Text(fmt.Sprintf("$%d.00", p.Amount)).Style(
        s.Width(s.Fill), s.TextAlign(s.End), s.FontWeight(500))
}).Style(s.Width(100), s.Grow(0))`} />

      <DocHeading id="row-actions">Row Actions</DocHeading>
      <p>
        Add a trailing cell for a <a href="/docs/components/dropdown-menu">Dropdown Menu</a>.
        Keep an <code>open</code> signal for each row so each menu toggles independently. Capture the
        payment directly, even when the table is sorted.
      </p>
      <CodeBlock lang="go" code={`// Reserve the same width in the header with ui.Box().Style(s.Width(55), s.Grow(0), s.Height(40)).
ui.Row().Style(s.Width(55), s.Grow(0), s.Padding(8), s.Align(s.Center)).Children(func() {
    button := components.Button("", components.ButtonProps{
        Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS,
        Icon: more, Title: "Open menu",
    })
    open := ui.NewSignal(false)
    components.DropdownMenu(button, open, components.DropdownMenuProps{
        Width: 176, AlignEnd: true,
    }, func() {
        components.DropdownMenuLabel("Actions")
        components.DropdownMenuItem("Copy payment ID",
            components.DropdownMenuItemProps{}).OnClick(func() {
            ui.Current().WriteClipboard(p.ID)
            open.Set(false)
        })
    })
})`} />
      <p>The <a href="#demo">full example</a> also opens a dialog for customer and payment details.</p>

      <DocHeading id="pagination">Pagination</DocHeading>
      <p>
        The first example fits all five payments on one page. This one shows three at a
        time. Select all three rows, then click <strong>Next</strong> to see how selection
        carries across pages.
      </p>
      <Example
        id="pagination-example"
        demo="datatable/pagination"
        source={demoSrc}
        height={338}
        align="start"
        scroll
        preview={<PaymentsPreview pageSize={3} />}
      />
      <h3>Keep the table state</h3>
      <p>
        Views rebuild reactively when the signals they read change. Keep the page index,
        filter and selection in signals on a state struct. Map signals are not comparable, so
        declare them with <code>ui.NewSignalFunc</code> and replace the map on change.
      </p>
      <CodeBlock lang="go" code={`type tableState struct {
    filter   *ui.Signal[string]
    sorting  *ui.Signal[components.DataTableSort]
    page     *ui.Signal[int]
    selected *ui.Signal[map[string]bool]
    hidden   *ui.Signal[map[string]bool]
}

func newTableState() *tableState {
    return &tableState{
        filter:   ui.NewSignal(""),
        sorting:  ui.NewSignal(components.DataTableSort{}),
        page:     ui.NewSignal(0),
        selected: ui.NewSignalFunc(map[string]bool{}, nil),
        hidden:   ui.NewSignalFunc(map[string]bool{}, nil),
    }
}`} />
      <h3>Add pagination controls</h3>
      <p>Slice the results after filtering and sorting inside <code>ui.Dynamic</code> so the rows and controls rebuild when the page changes. Clamp the page index so even an empty result is safe to slice.</p>
      <CodeBlock lang="go" code={`root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16))
root.Children(func() {
    ui.Dynamic(func() {
        const pageSize = 3
        pages := max(1, (len(payments)+pageSize-1)/pageSize)
        current := min(s.page.Get(), pages-1)
        start := current * pageSize
        page := payments[start:min(start+pageSize, len(payments))]
        basicTable(page)

        ui.Row().Style(s.Gap(8)).Children(func() {
            components.Button("Previous", components.ButtonProps{
                Variant: components.ButtonOutline, Disabled: current == 0,
            }).OnClick(func() {
                s.page.Set(current - 1)
            })
            components.Button("Next", components.ButtonProps{
                Variant: components.ButtonOutline, Disabled: current+1 >= pages,
            }).OnClick(func() {
                s.page.Set(current + 1)
            })
        })
    })
})`} />

      <DocHeading id="sorting">Sorting</DocHeading>
      <p>
        Replace the Email header with <code>DataTableSortHeader</code>, passing the sorting
        signal. Each click cycles through ascending, descending, and the original order.
        The header updates the signal; your code sorts the slice.
      </p>
      <CodeBlock lang="go" code={`components.DataTableSortHeader("Email", "email", s.sorting)
ui.Watch(func() components.DataTableSort { return s.sorting.Get() },
    func(next, prev components.DataTableSort) {
        if next != prev {
            s.page.Set(0)
        }
    })`} />
      <p>Make a copy before sorting so that clearing the sort restores the input order.</p>
      <CodeBlock lang="go" code={`matches := append([]Payment(nil), payments...)
sorting := s.sorting.Get()
if sorting.Key == "email" {
    sort.SliceStable(matches, func(i, j int) bool {
        if sorting.Desc {
            i, j = j, i
        }
        return matches[i].Email < matches[j].Email
    })
}`} />

      <DocHeading id="filtering">Filtering</DocHeading>
      <p>
        Put an <a href="/docs/components/input">Input</a> above the table. Instead of
        copying every row into <code>matches</code>, collect only the emails that
        contain the query. Reset to page one when the query changes.
      </p>
      <CodeBlock lang="go" code={`input := components.Input(s.filter, components.InputProps{
    Placeholder: "Filter emails...",
}).Style(s.MaxWidth(384))
ui.Watch(s.filter.Get, func(query, prev string) {
    if query != prev {
        s.page.Set(0)
    }
})

query := strings.ToLower(s.filter.Get())
matches := make([]Payment, 0, len(payments))
for _, p := range payments {
    if strings.Contains(strings.ToLower(p.Email), query) {
        matches = append(matches, p)
    }
}`} />
      <p>When there are no matches, keep the headers and render a single centered “No results.” message in the body.</p>

      <DocHeading id="visibility">Visibility</DocHeading>
      <p>
        Use a checkable menu item for each data column. Share the same visibility
        check between the header and every row. Keep the selection and action
        columns visible so the controls are always available.
      </p>
      <CodeBlock lang="go" code={`func (s *tableState) isHidden(key string) bool { return s.hidden.Get()[key] }

func (s *tableState) toggleHidden(key string) {
    m := make(map[string]bool, len(s.hidden.Peek())+1)
    for k, v := range s.hidden.Peek() {
        m[k] = v
    }
    m[key] = !m[key]
    s.hidden.Set(m)
}

// Inside the Columns dropdown:
components.DropdownMenuCheckItem("Status", func() bool { return !s.isHidden("status") }).
    OnClick(func() { s.toggleHidden("status") })

// In the header:
if !s.isHidden("status") {
    components.TableHeaderCell("Status").Style(s.Width(119), s.Grow(0))
}
// In each row:
if !s.isHidden("status") {
    components.TableCell(p.Status).Style(s.Width(119), s.Grow(0))
}`} />

      <DocHeading id="row-selection">Row Selection</DocHeading>
      <p>
        Use a <a href="/docs/components/checkbox">Checkbox</a> in the first cell and{" "}
        <code>TableSelectedRow</code> to highlight selected payments. Store the
        selection by ID so sorting and filtering do not change it.
      </p>
      <CodeBlock lang="go" code={`for _, p := range page {
    components.TableSelectedRow(func() bool { return s.selected.Get()[p.ID] }, func() {
        ui.Row().Style(s.Width(33), s.Grow(0), s.PaddingStart(8)).Children(func() {
            checked := ui.NewSignal(s.isSelected(p.ID))
            components.Checkbox(checked, components.CheckboxProps{
                Title: "Select row",
            })
            ui.Watch(checked.Get, func(on, _ bool) {
                if on == s.selected.Peek()[p.ID] {
                    return
                }
                s.setSelected(p.ID, on)
            })
        })
        row(p)
    }).Key(p.ID)
}`} />
      <h3>Show selected rows</h3>
      <p>
        The header checkbox controls only the current page. The footer counts
        selected payments across <em>all</em> matching pages, excluding rows hidden by the filter.
      </p>
      <CodeBlock lang="go" code={`func (s *tableState) isSelected(id string) bool { return s.selected.Get()[id] }

func (s *tableState) setSelected(id string, on bool) {
    m := make(map[string]bool, len(s.selected.Peek())+1)
    for k, v := range s.selected.Peek() {
        m[k] = v
    }
    m[id] = on
    s.selected.Set(m)
}

func (s *tableState) count(rows []Payment) int {
    n := 0
    for _, p := range rows {
        if s.isSelected(p.ID) {
            n++
        }
    }
    return n
}

// First cell of the header:
ui.Row().Style(s.Width(33), s.Grow(0), s.PaddingStart(8)).Children(func() {
    checked := ui.NewSignal(len(page) > 0 && s.count(page) == len(page))
    components.Checkbox(checked, components.CheckboxProps{
        Title: "Select all", Disabled: len(page) == 0,
    })
    ui.Watch(checked.Get, func(on, _ bool) {
        for _, p := range page {
            s.setSelected(p.ID, on)
        }
    })
})

// Footer:
summary := fmt.Sprintf("%d of %d row(s) selected.", s.count(matches), len(matches))
ui.Text(summary)`} />

      <DocHeading id="reusable-components">Reusable Components</DocHeading>
      <p>
        The <a href="#demo">complete Go example</a> keeps the data and labels
        separate from the controls. Reuse the pieces you need:
      </p>
      <h3>Column header</h3>
      <p>Use a stable key like <code>"email"</code> with <code>DataTableSortHeader</code>. The label can change with the language.</p>
      <h3>Pagination</h3>
      <p>Pass the filtered slice and page count to <code>footer</code>. It renders the selection summary and disables unavailable pages.</p>
      <h3>Column toggle</h3>
      <p>Keep the hideable keys and their display names together in <code>columnToggle</code>. Hiding a column leaves the underlying payments intact.</p>
      <CodeBlock lang="go" code={`func Demo() {
    paymentTable(payments, 5, english)
}

func Pagination() {
    paymentTable(payments, 3, english)
}`} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the same table in <a href="/docs/components/direction">DirectionProvider</a>.
        Use Arabic labels and currency formatting while keeping the same payment IDs and column keys.
      </p>
      <Example
        id="rtl-example"
        demo="datatable/rtl"
        source={demoSrc}
        height={420}
        align="start"
        scroll
        preview={<PaymentsPreview rtl />}
      />
    </DocsPage>
  )
}
