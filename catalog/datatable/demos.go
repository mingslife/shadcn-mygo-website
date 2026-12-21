package datatable

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Payment struct {
	ID, Status, Email string
	Amount            int // USD, in whole dollars for this sample
}

var payments = []Payment{
	{"m5gr84i9", "Success", "ken99@example.com", 316},
	{"3u1reuv4", "Success", "abe45@example.com", 242},
	{"derv1ws0", "Processing", "monserrat44@example.com", 837},
	{"5kma53ae", "Success", "silas22@example.com", 874},
	{"bhqecj4p", "Failed", "carmella@example.com", 721},
}

type tableState struct {
	filter      string
	sorting     components.DataTableSort
	page        int
	selected    map[string]bool
	hidden      map[string]bool
	columnsOpen bool
	detailsOpen bool
	title, info string
}

func Demo(c *ui.Context)       { paymentTable(c, payments, 5, english) }
func Pagination(c *ui.Context) { paymentTable(c, payments, 3, english) }

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		paymentTable(c, payments, 5, arabic)
	}).Fill()
}

// Work on a copy so clearing the sort restores the original order.
func (s *tableState) matching(rows []Payment) []Payment {
	query := strings.ToLower(s.filter)
	matches := make([]Payment, 0, len(rows))
	for _, p := range rows {
		if strings.Contains(strings.ToLower(p.Email), query) {
			matches = append(matches, p)
		}
	}
	if s.sorting.Key == "email" {
		sort.SliceStable(matches, func(i, j int) bool {
			if s.sorting.Desc {
				i, j = j, i
			}
			return matches[i].Email < matches[j].Email
		})
	}
	return matches
}

func (s *tableState) count(rows []Payment) int {
	n := 0
	for _, p := range rows {
		if s.selected[p.ID] {
			n++
		}
	}
	return n
}

func paymentTable(c *ui.Context, rows []Payment, pageSize int, t labels) {
	tk := theme.TokensOf(c)
	root := ui.Column(c).Fill().Gap(16)
	s := ui.Local(root, "payments", func() tableState {
		return tableState{selected: map[string]bool{}, hidden: map[string]bool{}}
	})
	root.Children(func() {
		ui.Row(c).FillWidth().Gap(8).Justify(ui.SpaceBetween).Children(func() {
			input := components.Input(c, &s.filter, components.InputProps{Placeholder: t.filter})
			input.Grow(1).Basis(0).MinWidth(0).MaxWidth(384)
			if input.Changed() {
				s.page = 0
			}
			s.columnToggle(c, t)
		})

		matches := s.matching(rows)
		pages := max(1, (len(matches)+pageSize-1)/pageSize)
		s.page = min(s.page, pages-1)
		start := s.page * pageSize
		page := matches[start:min(start+pageSize, len(matches))]

		// The preview has 20px of padding on each side. Keep the table
		// readable on smaller screens by scrolling just the bordered area.
		width, _ := c.Size()
		tableWidth := max(504, width-2*(20+1))
		frame := ui.ScrollHorizontal(c).FillWidth().Shrink(0).Radius(tk.Radius-2).Border(1, tk.Border).Clip()
		frame.Children(func() {
			components.Table(c, components.TableProps{Width: tableWidth}, func() {
				components.TableHeader(c, func() {
					components.TableRow(c, func() { s.header(c, page, t) }).Justify(ui.SpaceBetween)
				})
				components.TableBody(c, func() {
					if len(page) == 0 {
						ui.Box(c).FillWidth().Height(96).Center().Children(func() {
							ui.Text(c, t.empty).FontSize(14).TextColor(tk.Foreground)
						})
					}
					for _, p := range page {
						components.TableSelectedRow(c.Key(p.ID), s.selected[p.ID], func() {
							s.row(c, p, t)
						}).Justify(ui.SpaceBetween)
					}
				})
			})
		})
		s.footer(c, matches, pages, t)
	})
	components.Dialog(c, &s.detailsOpen, components.DialogProps{Title: s.title, Width: 360}, func() {
		components.DialogHeader(c, s.title, s.info)
		components.DialogFooter(c, func() {
			if components.Button(c, t.close, components.ButtonProps{}).Clicked() {
				s.detailsOpen = false
			}
		})
	})
}

func (s *tableState) columnToggle(c *ui.Context, t labels) {
	button := components.Button(c, t.columns, components.ButtonProps{
		Variant: components.ButtonOutline, Icon: chevronDown, IconEnd: true,
	})
	components.DropdownMenu(c, button, &s.columnsOpen, components.DropdownMenuProps{Width: 176, AlignEnd: true}, func() {
		for _, col := range []struct{ key, label string }{
			{"status", t.status}, {"email", t.email}, {"amount", t.amount},
		} {
			if _, clicked := components.DropdownMenuCheckItem(c, col.label, !s.hidden[col.key]); clicked {
				s.hidden[col.key] = !s.hidden[col.key]
				c.Invalidate()
			}
		}
	})
}

func (s *tableState) header(c *ui.Context, page []Payment, t labels) {
	ui.Row(c).Width(40).PaddingX(8).Children(func() {
		n := s.count(page)
		checked := n > 0 && n == len(page)
		box := components.Checkbox(c, &checked, components.CheckboxProps{Title: t.all, Disabled: len(page) == 0})
		if box.Changed() {
			for _, p := range page {
				s.selected[p.ID] = checked
			}
			c.Invalidate()
		} else if n > 0 && !checked {
			tk := theme.TokensOf(c)
			box.Mixed().Background(tk.Primary).Border(1, tk.Primary).Children(func() {
				ui.Box(c).Size(9, 2).Radius(1).Background(tk.PrimaryForeground)
			})
		}
	})
	if !s.hidden["status"] {
		components.TableHeaderCell(c, t.status).Basis(100)
	}
	if !s.hidden["email"] {
		before := s.sorting
		components.DataTableSortHeader(c, t.email, "email", &s.sorting).Basis(218).Grow(2)
		if before != s.sorting {
			s.page = 0
		}
	}
	if !s.hidden["amount"] {
		components.TableHeaderCell(c, t.amount).Basis(96).Justify(t.amountAlign)
	}
	ui.Box(c).Size(40, 40)
}

func (s *tableState) row(c *ui.Context, p Payment, t labels) {
	ui.Row(c).Width(40).PaddingX(8).Children(func() {
		checked := s.selected[p.ID]
		if components.Checkbox(c, &checked, components.CheckboxProps{Title: t.selectRow}).Changed() {
			s.selected[p.ID] = checked
			c.Invalidate()
		}
	})
	if !s.hidden["status"] {
		components.TableCell(c, t.statusText[p.Status]).Basis(100)
	}
	if !s.hidden["email"] {
		components.TableCell(c, p.Email).Basis(218).Grow(2)
	}
	if !s.hidden["amount"] {
		components.TableCellElement(c, func() {
			ui.Text(c, t.currency(p.Amount)).SingleLine().FillWidth().TextAlign(t.amountAlign).
				FontSize(14).FontWeight(500).TextColor(theme.TokensOf(c).Foreground)
		}).Basis(96)
	}
	ui.Row(c).Width(40).Height(40).Center().Children(func() { s.actions(c, p, t) })
}

func (s *tableState) actions(c *ui.Context, p Payment, t labels) {
	button := components.Button(c, "", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: more, Title: t.menu,
	})
	open := ui.Local(button, "open", func() bool { return false })
	components.DropdownMenu(c, button, open, components.DropdownMenuProps{Width: 176, AlignEnd: true}, func() {
		components.DropdownMenuLabel(c, t.actions)
		if _, clicked := components.DropdownMenuItem(c, t.copyID, components.DropdownMenuItemProps{}); clicked {
			c.WriteClipboard(p.ID)
			*open = false
		}
		components.DropdownMenuSeparator(c)
		if _, clicked := components.DropdownMenuItem(c, t.customer, components.DropdownMenuItemProps{}); clicked {
			s.title, s.info = t.customer, p.Email
			s.detailsOpen, *open = true, false
		}
		if _, clicked := components.DropdownMenuItem(c, t.details, components.DropdownMenuItemProps{}); clicked {
			s.title = t.details
			s.info = fmt.Sprintf("%s · %s\n%s · %s", p.ID, p.Email, t.statusText[p.Status], t.currency(p.Amount))
			s.detailsOpen, *open = true, false
		}
	})
}

func (s *tableState) footer(c *ui.Context, matches []Payment, pages int, t labels) {
	ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
		summary := fmt.Sprintf(t.summary, s.count(matches), len(matches))
		ui.Text(c, summary).SingleLine().FontSize(14).TextColor(theme.TokensOf(c).MutedForeground).Grow(1)
		ui.Row(c).Gap(8).Children(func() {
			prev := components.Button(c, t.previous, components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Disabled: s.page == 0,
			})
			next := components.Button(c, t.next, components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Disabled: s.page+1 >= pages,
			})
			if prev.Clicked() {
				s.page--
				c.Invalidate()
			}
			if next.Clicked() {
				s.page++
				c.Invalidate()
			}
		})
	})
}

type labels struct {
	filter, columns, status, email, amount string
	actions, copyID, customer, details     string
	all, selectRow, menu, empty, close     string
	summary, previous, next                string
	statusText                             map[string]string
	amountAlign                            ui.Align
	currency                               func(int) string
}

var english = labels{
	filter: "Filter emails...", columns: "Columns", status: "Status", email: "Email", amount: "Amount",
	actions: "Actions", copyID: "Copy payment ID", customer: "View customer", details: "View payment details",
	all: "Select all", selectRow: "Select row", menu: "Open menu", empty: "No results.", close: "Close",
	summary: "%d of %d row(s) selected.", previous: "Previous", next: "Next",
	statusText:  map[string]string{"Success": "Success", "Processing": "Processing", "Failed": "Failed"},
	amountAlign: ui.End, currency: func(amount int) string { return fmt.Sprintf("$%d.00", amount) },
}

var arabic = labels{
	filter: "تصفية البريد الإلكتروني...", columns: "الأعمدة", status: "الحالة", email: "البريد الإلكتروني", amount: "المبلغ",
	actions: "الإجراءات", copyID: "نسخ معرف الدفع", customer: "عرض العميل", details: "عرض تفاصيل الدفع",
	all: "تحديد الكل", selectRow: "تحديد الصف", menu: "فتح القائمة", empty: "لا توجد نتائج.", close: "إغلاق",
	summary: "%d من %d صف(وف) محدد.", previous: "السابق", next: "التالي",
	statusText:  map[string]string{"Success": "ناجح", "Processing": "قيد المعالجة", "Failed": "فشل"},
	amountAlign: ui.Start,
	currency: func(amount int) string {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return '٠' + (r - '0')
			}
			return r
		}, fmt.Sprintf("\u200f%d٫00\u00a0US$", amount))
	},
}

var (
	chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	more        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
)
