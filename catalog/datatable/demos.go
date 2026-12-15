package datatable

import (
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type payment struct {
	id     string
	status string
	email  string
	amount float64
}

var rows = []payment{
	{"INV001", "Paid", "ken99@example.com", 316},
	{"INV002", "Pending", "abe45@example.com", 242},
	{"INV003", "Unpaid", "monserrat44@example.com", 837},
	{"INV004", "Paid", "silas22@example.com", 874},
	{"INV005", "Failed", "carmella@example.com", 721},
	{"INV006", "Paid", "jason78@example.com", 450},
	{"INV007", "Pending", "sarah13@example.com", 190},
}

// The demo's state lives outside the build: locals would reset each frame.
var (
	filter   string
	sorting  components.DataTableSort
	selected = map[string]bool{}
	page     = 1
	pageSize = "5"
)

// Demo is the docs' payments table: filter, sortable columns, row
// selection and paging.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	// Filter, then sort, then page.
	shown := make([]payment, 0, len(rows))
	for _, r := range rows {
		if filter == "" || strings.Contains(strings.ToLower(r.email), strings.ToLower(filter)) {
			shown = append(shown, r)
		}
	}
	sort.SliceStable(shown, func(i, j int) bool {
		a, b := shown[i], shown[j]
		switch sorting.Key {
		case "email":
			if sorting.Desc {
				return a.email > b.email
			}
			return a.email < b.email
		case "amount":
			if sorting.Desc {
				return a.amount > b.amount
			}
			return a.amount < b.amount
		}
		return false
	})
	size, _ := strconv.Atoi(pageSize)
	pages := (len(shown) + size - 1) / size
	if pages == 0 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	lo := (page - 1) * size
	hi := min(lo+size, len(shown))
	window := shown[lo:hi]
	allChecked := len(window) > 0
	for _, r := range window {
		if !selected[r.id] {
			allChecked = false
		}
	}
	ui.Column(c).Gap(12).Width(640).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().Children(func() {
			f := components.Input(c, &filter, components.InputProps{Placeholder: "Filter emails…"})
			f.Width(240)
		})
		ui.Column(c).FillWidth().Radius(tk.Radius).Border(1, tk.Border).Clip().Children(func() {
			components.Table(c, components.TableProps{}, func() {
				components.TableHeader(c, func() {
					components.TableRow(c, func() {
						ui.Row(c).Width(40).PaddingX(8).AlignItems(ui.Center).Shrink(0).Children(func() {
							head := allChecked
							components.Checkbox(c, &head, components.CheckboxProps{Title: "Select all"})
							if head != allChecked {
								for _, r := range window {
									selected[r.id] = head
								}
							}
						})
						components.TableHeaderCell(c, "Status")
						components.DataTableSortHeader(c, "Email", "email", &sorting)
						components.DataTableSortHeader(c, "Amount", "amount", &sorting)
					})
				})
				components.TableBody(c, func() {
					for _, r := range window {
						r := r
						components.TableSelectedRow(c, selected[r.id], func() {
							ui.Row(c).Width(40).Height(41).PaddingX(8).AlignItems(ui.Center).Shrink(0).Children(func() {
								on := selected[r.id]
								components.Checkbox(c, &on, components.CheckboxProps{Title: "Select " + r.id})
								selected[r.id] = on
							})
							components.TableCellElement(c, func() {
								v := components.BadgeSecondary
								if r.status == "Failed" {
									v = components.BadgeDestructive
								}
								components.Badge(c, r.status, components.BadgeProps{Variant: v})
							})
							components.TableCell(c, r.email)
							components.TableCell(c, "$"+strconv.FormatFloat(r.amount, 'f', 2, 64))
						})
					}
					if len(window) == 0 {
						components.TableRow(c, func() {
							components.TableCell(c, "No results.")
						})
					}
				})
			})
		})
		ui.Row(c).AlignItems(ui.Center).Gap(16).FillWidth().Children(func() {
			n := 0
			for _, v := range selected {
				if v {
					n++
				}
			}
			ui.Text(c, strconv.Itoa(n)+" of "+strconv.Itoa(len(rows))+" row(s) selected.").
				SingleLine().FontSize(14).TextColor(tk.MutedForeground).Grow(1)
			ui.Text(c, "Rows per page").SingleLine().FontSize(14).FontWeight(500).
				TextColor(tk.Foreground)
			components.Select(c, &pageSize, components.SelectProps{
				Options: []string{"5", "10"}, Width: 70, Title: "Rows per page",
			})
			ui.Text(c, "Page "+strconv.Itoa(page)+" of "+strconv.Itoa(pages)).
				SingleLine().FontSize(14).FontWeight(500).TextColor(tk.Foreground)
			if components.Button(c, "", components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: leftIcon,
				Title: "Previous page", Disabled: page <= 1,
			}).Clicked() {
				page--
			}
			if components.Button(c, "", components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: rightIcon,
				Title: "Next page", Disabled: page >= pages,
			}).Clicked() {
				page++
			}
		})
	})
}

var (
	leftIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	rightIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)
