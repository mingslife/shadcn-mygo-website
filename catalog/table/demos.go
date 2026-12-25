package table

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type invoice struct {
	id, status, method, amount string
}

var invoices = []invoice{
	{"INV001", "Paid", "Credit Card", "$250.00"},
	{"INV002", "Pending", "PayPal", "$150.00"},
	{"INV003", "Unpaid", "Bank Transfer", "$350.00"},
	{"INV004", "Paid", "Credit Card", "$450.00"},
	{"INV005", "Paid", "PayPal", "$550.00"},
	{"INV006", "Pending", "Bank Transfer", "$200.00"},
	{"INV007", "Unpaid", "Credit Card", "$300.00"},
}

// invoiceHead draws the header row: Invoice fixed 100 wide as w-[100px],
// Amount right-aligned as text-right.
func invoiceHead(invoiceLabel, status, method, amount string) {
	tk := theme.TokensOf()
	components.TableRow(func() {
		components.TableHeaderCell(invoiceLabel).Style(s.Grow(0)).Style(s.Basis(100))
		components.TableHeaderCell(status)
		components.TableHeaderCell(method)
		ui.Row().Style(s.Align(s.Center), s.Height(40), s.Padding(0, 8, 0, 8), s.NoShrink(true), s.Grow(1), s.Justify(s.End)).Children(func() {
			ui.Text(amount).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
		})
	})
}

// invoiceRow draws one body row: the id in the medium weight, the amount
// right-aligned.
func invoiceRow(in invoice, status, method string) {
	tk := theme.TokensOf()
	components.TableRow(func() {
		components.TableCellElement(func() {
			ui.Text(in.id).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
		}).Style(s.Grow(0)).Style(s.Basis(100))
		components.TableCell(status)
		components.TableCell(method)
		components.TableCellElement(func() {
			ui.Text(in.amount).Style(s.FontSize(14), s.FixedLineHeight(20), s.Width(s.Fill), s.TextAlign(s.End), s.TextColor(tk.Foreground))
		})
	})
}

// totalRow draws the footer: the label spans three columns as colSpan={3}.
func totalRow(total, amount string) {
	tk := theme.TokensOf()
	components.TableFooter(func() {
		components.TableCellElement(func() {
			ui.Text(total).Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
		}).Style(s.Grow(3))
		components.TableCellElement(func() {
			ui.Text(amount).Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.Width(s.Fill), s.TextAlign(s.End), s.TextColor(tk.Foreground))
		})
	})
}

func Demo() {
	ui.Column().Children(func() {
		components.Table(components.TableProps{Width: 560}, func() {
			components.TableHeader(func() {
				invoiceHead("Invoice", "Status", "Method", "Amount")
			})
			components.TableBody(func() {
				for _, in := range invoices {
					invoiceRow(in, in.status, in.method)
				}
			})
			totalRow("Total", "$2,500.00")
		})
		components.TableCaption("A list of your recent invoices.")
	})
}

// FooterExample is the hero over three invoices, showing the totals row.
func FooterExample() {
	ui.Column().Children(func() {
		components.Table(components.TableProps{Width: 560}, func() {
			components.TableHeader(func() {
				invoiceHead("Invoice", "Status", "Method", "Amount")
			})
			components.TableBody(func() {
				for _, in := range invoices[:3] {
					invoiceRow(in, in.status, in.method)
				}
			})
			totalRow("Total", "$2,500.00")
		})
		components.TableCaption("A list of your recent invoices.")
	})
}

var moreIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))

var products = [3][2]string{
	{"Wireless Mouse", "$29.99"},
	{"Mechanical Keyboard", "$129.99"},
	{"USB-C Hub", "$49.99"},
}

var actionsOpen = [3]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}

// rowMenu is the ghost icon button opening Edit / Duplicate / Delete,
// aligned to the cell's end as align="end".
func rowMenu(i int) {
	b := components.Button("", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
		Icon: moreIcon, Title: "Open menu",
	})
	components.DropdownMenu(b, actionsOpen[i], components.DropdownMenuProps{AlignEnd: true}, func() {
		components.DropdownMenuItem("Edit", components.DropdownMenuItemProps{}).OnClick(func() {
			actionsOpen[i].Set(false)
		})
		components.DropdownMenuItem("Duplicate", components.DropdownMenuItemProps{}).OnClick(func() {
			actionsOpen[i].Set(false)
		})
		components.DropdownMenuSeparator()
		components.DropdownMenuItem("Delete", components.DropdownMenuItemProps{Destructive: true}).OnClick(func() {
			actionsOpen[i].Set(false)
		})
	})
}

// Actions shows a per-row dropdown menu behind a ghost icon button.
func Actions() {
	tk := theme.TokensOf()
	components.Table(components.TableProps{Width: 560}, func() {
		components.TableHeader(func() {
			components.TableRow(func() {
				components.TableHeaderCell("Product")
				components.TableHeaderCell("Price")
				ui.Row().Style(s.Align(s.Center), s.Height(40), s.Padding(0, 8, 0, 8), s.NoShrink(true), s.Grow(1), s.Justify(s.End)).Children(func() {
					ui.Text("Actions").Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
				})
			})
		})
		components.TableBody(func() {
			for i, p := range products {
				i, p := i, p
				components.TableRow(func() {
					components.TableCellElement(func() {
						ui.Text(p[0]).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
					})
					components.TableCell(p[1])
					components.TableCellElement(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
							rowMenu(i)
						})
					})
				})
			}
		})
	})
}

// RTL lays the hero out right to left with Arabic labels.
func RTL() {
	language := ui.NewSignal("Arabic (العربية)")
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(language, components.SelectProps{
				Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
				Width:   144, Title: "Language",
			})
		})
		ui.Dynamic(func() {
			dir := components.DirectionRightToLeft
			labels := [6]string{"الفاتورة", "الحالة", "الطريقة", "المبلغ", "المجموع", "قائمة بفواتيرك الأخيرة."}
			status := map[string]string{"Paid": "مدفوع", "Pending": "قيد الانتظار", "Unpaid": "غير مدفوع"}
			method := map[string]string{"Credit Card": "بطاقة ائتمانية", "PayPal": "PayPal", "Bank Transfer": "تحويل بنكي"}
			switch language.Get() {
			case "English":
				dir = components.DirectionLeftToRight
				labels = [6]string{"Invoice", "Status", "Method", "Amount", "Total", "A list of your recent invoices."}
				status = map[string]string{"Paid": "Paid", "Pending": "Pending", "Unpaid": "Unpaid"}
				method = map[string]string{"Credit Card": "Credit Card", "PayPal": "PayPal", "Bank Transfer": "Bank Transfer"}
			case "Hebrew (עברית)":
				labels = [6]string{"חשבונית", "סטטוס", "שיטה", "סכום", `סה"כ`, "רשימת החשבוניות האחרונות שלך."}
				status = map[string]string{"Paid": "שולם", "Pending": "ממתין", "Unpaid": "לא שולם"}
				method = map[string]string{"Credit Card": "כרטיס אשראי", "PayPal": "PayPal", "Bank Transfer": "העברה בנקאית"}
			}
			components.DirectionProvider(dir, func() {
				ui.Dynamic(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						components.Table(components.TableProps{Width: min(560, max(1, ui.Current().Size().Get().Width-40))}, func() {
							components.TableHeader(func() { invoiceHead(labels[0], labels[1], labels[2], labels[3]) })
							components.TableBody(func() {
								for _, in := range invoices {
									invoiceRow(in, status[in.status], method[in.method])
								}
							})
							totalRow(labels[4], "$2,500.00")
						})
						components.TableCaption(labels[5])
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
