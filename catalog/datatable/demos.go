package datatable

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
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
	filter      *ui.Signal[string]
	sorting     *ui.Signal[components.DataTableSort]
	page        *ui.Signal[int]
	selected    *ui.Signal[map[string]bool]
	hidden      *ui.Signal[map[string]bool]
	columnsOpen *ui.Signal[bool]
	detailsOpen *ui.Signal[bool]
	title, info *ui.Signal[string]
}

func newTableState() *tableState {
	return &tableState{
		filter:      ui.NewSignal(""),
		sorting:     ui.NewSignal(components.DataTableSort{}),
		page:        ui.NewSignal(0),
		selected:    ui.NewSignalFunc(map[string]bool{}, nil),
		hidden:      ui.NewSignalFunc(map[string]bool{}, nil),
		columnsOpen: ui.NewSignal(false),
		detailsOpen: ui.NewSignal(false),
		title:       ui.NewSignal(""),
		info:        ui.NewSignal(""),
	}
}

func (s *tableState) isSelected(id string) bool { return s.selected.Get()[id] }

func (s *tableState) setSelected(id string, on bool) {
	m := make(map[string]bool, len(s.selected.Peek())+1)
	for k, v := range s.selected.Peek() {
		m[k] = v
	}
	m[id] = on
	s.selected.Set(m)
}

func (s *tableState) isHidden(key string) bool { return s.hidden.Get()[key] }

func (s *tableState) toggleHidden(key string) {
	m := make(map[string]bool, len(s.hidden.Peek())+1)
	for k, v := range s.hidden.Peek() {
		m[k] = v
	}
	m[key] = !m[key]
	s.hidden.Set(m)
}

func Demo()       { paymentTable(payments, 5, english) }
func Pagination() { paymentTable(payments, 3, english) }

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		paymentTable(payments, 5, arabic)
	}).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Work on a copy so clearing the sort restores the original order.
func (s *tableState) matching(rows []Payment) []Payment {
	query := strings.ToLower(s.filter.Get())
	matches := make([]Payment, 0, len(rows))
	for _, p := range rows {
		if strings.Contains(strings.ToLower(p.Email), query) {
			matches = append(matches, p)
		}
	}
	sorting := s.sorting.Get()
	if sorting.Key == "email" {
		sort.SliceStable(matches, func(i, j int) bool {
			if sorting.Desc {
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
		if s.isSelected(p.ID) {
			n++
		}
	}
	return n
}

func paymentTable(rows []Payment, pageSize int, t labels) {
	tk := theme.TokensOf()
	s := newTableState()
	// As the docs demo: the toolbar and footer carry py-4 (16) and there is no
	// gap between the blocks.
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.PaddingY(16)).Children(func() {
			input := components.Input(s.filter, components.InputProps{Placeholder: t.filter})
			input.Style(style.Grow(1)).Style(style.Basis(0)).Style(style.MinWidth(0)).Style(style.MaxWidth(384))
			ui.Watch(s.filter.Get, func(_, _ string) {
				if s.page.Peek() != 0 {
					s.page.Set(0)
				}
			})
			ui.Watch(s.sorting.Get, func(_, _ components.DataTableSort) {
				if s.page.Peek() != 0 {
					s.page.Set(0)
				}
			})
			s.columnToggle(t)
		})

		ui.Dynamic(func() {
			// Subscribe the rebuild to the table's inputs: reads inside Children
			// builders run under their own scopes.
			_ = s.filter.Get()
			_ = s.sorting.Get()
			_ = s.selected.Get()
			_ = s.hidden.Get()
			matches := s.matching(rows)
			pages := max(1, (len(matches)+pageSize-1)/pageSize)
			page := s.page.Get()
			if page > pages-1 {
				page = pages - 1
				s.page.Set(page)
			}
			start := page * pageSize
			pageRows := matches[start:min(start+pageSize, len(matches))]

			// The preview has 20px of padding on each side. Keep the table
			// readable on smaller screens by scrolling just the bordered area.
			width := ui.Current().Size().Get().Width
			tableWidth := max(504, width-2*(20+1))
			frame := ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill), style.NoShrink(true), style.Radius(tk.Radius-2), style.BorderWidth(1), style.BorderColor(tk.Border))
			frame.Children(func() {
				components.Table(components.TableProps{Width: tableWidth}, func() {
					components.TableHeader(func() {
						components.TableRow(func() { s.header(pageRows, t) })
					})
					components.TableBody(func() {
						if len(pageRows) == 0 {
							ui.Box().Style(style.Width(style.Fill), style.Height(96), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
								ui.Text(t.empty).Style(style.FontSize(14), style.TextColor(tk.Foreground))
							})
						}
						for i, p := range pageRows {
							p := p
							row := components.TableSelectedRow(func() bool { return s.selected.Get()[p.ID] }, func() {
								s.row(p, t)
							})
							// As TableBody's [&_tr:last-child]:border-0: the last row has no
							// rule above the container's border.
							if i == len(pageRows)-1 {
								row.Style(style.BorderWidth(0, 0, 0, 0))
							}
						}
					})
				})
			})
			s.footer(matches, pages, page, t)
		})
	})
	ui.Dynamic(func() {
		components.Dialog(s.detailsOpen, components.DialogProps{Title: s.title.Get(), Width: 360}, func() {
			components.DialogHeader(s.title.Get(), s.info.Get())
			components.DialogFooter(func() {
				components.Button(t.close, components.ButtonProps{}).OnClick(func() {
					s.detailsOpen.Set(false)
				})
			})
		})
	})
}

func (s *tableState) columnToggle(t labels) {
	button := components.Button(t.columns, components.ButtonProps{
		Variant: components.ButtonOutline, Icon: chevronDown, IconEnd: true,
	})
	components.DropdownMenu(button, s.columnsOpen, components.DropdownMenuProps{Width: 176, AlignEnd: true}, func() {
		for _, col := range []struct{ key, label string }{
			{"status", t.status}, {"email", t.email}, {"amount", t.amount},
		} {
			col := col
			components.DropdownMenuCheckItem(col.label, func() bool { return !s.isHidden(col.key) }).OnClick(func() {
				s.toggleHidden(col.key)
				s.columnsOpen.Set(false)
			})
		}
	})
}

// Column widths follow the official demo (33 / 119 / flexible / 100 / 55): the
// checkbox cell drops its end padding as [&:has([role=checkbox])]:pr-0.
const (
	checkCol  = 33
	statusCol = 119
	amountCol = 100
	actionCol = 55
)

func (s *tableState) header(page []Payment, t labels) {
	ui.Row().Style(style.Width(checkCol), style.Grow(0), style.PaddingStart(8)).Children(func() {
		n := s.count(page)
		checked := ui.NewSignal(n > 0 && n == len(page))
		box := components.Checkbox(checked, components.CheckboxProps{Title: t.all, Disabled: len(page) == 0})
		ui.Watch(checked.Get, func(on, _ bool) {
			n := 0
			for _, p := range page {
				if s.selected.Peek()[p.ID] {
					n++
				}
			}
			if on == (len(page) > 0 && n == len(page)) {
				return
			}
			for _, p := range page {
				s.setSelected(p.ID, on)
			}
		})
		if n > 0 && !checked.Peek() {
			tk := theme.TokensOf()
			box.AccessMixed(true).Style(style.Background(tk.Primary), style.BorderWidth(1), style.BorderColor(tk.Primary)).Children(func() {
				ui.Box().Style(style.Width(9), style.Height(2), style.Radius(1), style.Background(tk.PrimaryForeground))
			})
		}
	})
	// The email column takes the leftover room; when it is hidden the status
	// column takes it instead so the table still fills its width.
	emailShown := !s.isHidden("email")
	if !s.isHidden("status") {
		cell := components.TableHeaderCell(t.status).Style(style.Width(statusCol), style.Grow(0))
		if !emailShown {
			cell.Style(style.Grow(1))
		}
	}
	if emailShown {
		components.DataTableSortHeader(t.email, "email", s.sorting).Style(style.Basis(0), style.Grow(1))
	}
	if !s.isHidden("amount") {
		components.TableHeaderCell(t.amount).Style(style.Width(amountCol), style.Grow(0)).Style(style.Justify(t.amountAlign))
	}
	ui.Box().Style(style.Width(actionCol), style.Grow(0), style.Height(40))
}

func (s *tableState) row(p Payment, t labels) {
	ui.Row().Style(style.Width(checkCol), style.Grow(0), style.PaddingStart(8)).Children(func() {
		checked := ui.NewSignal(s.isSelected(p.ID))
		components.Checkbox(checked, components.CheckboxProps{Title: t.selectRow})
		ui.Watch(checked.Get, func(on, _ bool) {
			if on == s.selected.Peek()[p.ID] {
				return
			}
			s.setSelected(p.ID, on)
		})
	})
	emailShown := !s.isHidden("email")
	if !s.isHidden("status") {
		cell := components.TableCell(t.statusText[p.Status]).Style(style.Width(statusCol), style.Grow(0))
		if !emailShown {
			cell.Style(style.Grow(1))
		}
	}
	if emailShown {
		components.TableCell(p.Email).Style(style.Basis(0), style.Grow(1))
	}
	if !s.isHidden("amount") {
		components.TableCellElement(func() {
			ui.Text(t.currency(p.Amount)).Style(style.SingleLine(true), style.Width(style.Fill), style.TextAlign(t.amountAlign), style.FontSize(14), style.FontWeight(500), style.TextColor(theme.TokensOf().Foreground))
		}).Style(style.Width(amountCol), style.Grow(0))
	}
	ui.Row().Style(style.Width(actionCol), style.Grow(0), style.Padding(8), style.Align(style.Center)).Children(func() { s.actions(p, t) })
}

func (s *tableState) actions(p Payment, t labels) {
	button := components.Button("", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: more, Title: t.menu,
	})
	open := ui.NewSignal(false)
	components.DropdownMenu(button, open, components.DropdownMenuProps{Width: 176, AlignEnd: true}, func() {
		components.DropdownMenuLabel(t.actions)
		components.DropdownMenuItem(t.copyID, components.DropdownMenuItemProps{}).OnClick(func() {
			ui.Current().WriteClipboard(p.ID)
			open.Set(false)
		})
		components.DropdownMenuSeparator()
		components.DropdownMenuItem(t.customer, components.DropdownMenuItemProps{}).OnClick(func() {
			s.title.Set(t.customer)
			s.info.Set(p.Email)
			open.Set(false)
			s.detailsOpen.Set(true)
		})
		components.DropdownMenuItem(t.details, components.DropdownMenuItemProps{}).OnClick(func() {
			s.title.Set(t.details)
			s.info.Set(fmt.Sprintf("%s · %s\n%s · %s", p.ID, p.Email, t.statusText[p.Status], t.currency(p.Amount)))
			open.Set(false)
			s.detailsOpen.Set(true)
		})
	})
}

func (s *tableState) footer(matches []Payment, pages, page int, t labels) {
	ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Wrap(true), style.Align(style.Center), style.PaddingY(16)).Children(func() {
		summary := fmt.Sprintf(t.summary, s.count(matches), len(matches))
		ui.Text(summary).Style(style.SingleLine(true), style.FontSize(14), style.TextColor(theme.TokensOf().MutedForeground), style.Grow(1))
		ui.Row().Style(style.Gap(8)).Children(func() {
			components.Button(t.previous, components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Disabled: page == 0,
			}).OnClick(func() {
				if s.page.Peek() > 0 {
					s.page.Set(s.page.Peek() - 1)
				}
			})
			components.Button(t.next, components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Disabled: page+1 >= pages,
			}).OnClick(func() {
				if s.page.Peek()+1 < pages {
					s.page.Set(s.page.Peek() + 1)
				}
			})
		})
	})
}

type labels struct {
	filter, columns, status, email, amount string
	actions, copyID, customer, details     string
	all, selectRow, menu, empty, close     string
	summary, previous, next                string
	statusText                             map[string]string
	amountAlign                            style.Alignment
	currency                               func(int) string
}

var english = labels{
	filter: "Filter emails...", columns: "Columns", status: "Status", email: "Email", amount: "Amount",
	actions: "Actions", copyID: "Copy payment ID", customer: "View customer", details: "View payment details",
	all: "Select all", selectRow: "Select row", menu: "Open menu", empty: "No results.", close: "Close",
	summary: "%d of %d row(s) selected.", previous: "Previous", next: "Next",
	statusText:  map[string]string{"Success": "Success", "Processing": "Processing", "Failed": "Failed"},
	amountAlign: style.End, currency: func(amount int) string { return fmt.Sprintf("$%d.00", amount) },
}

var arabic = labels{
	filter: "تصفية البريد الإلكتروني...", columns: "الأعمدة", status: "الحالة", email: "البريد الإلكتروني", amount: "المبلغ",
	actions: "الإجراءات", copyID: "نسخ معرف الدفع", customer: "عرض العميل", details: "عرض تفاصيل الدفع",
	all: "تحديد الكل", selectRow: "تحديد الصف", menu: "فتح القائمة", empty: "لا توجد نتائج.", close: "إغلاق",
	summary: "%d من %d صف(وف) محدد.", previous: "السابق", next: "التالي",
	statusText:  map[string]string{"Success": "ناجح", "Processing": "قيد المعالجة", "Failed": "فشل"},
	amountAlign: style.Start,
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
