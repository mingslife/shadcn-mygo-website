package table

import (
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
func invoiceHead(c *ui.Context, invoiceLabel, status, method, amount string) {
	tk := theme.TokensOf(c)
	components.TableRow(c, func() {
		components.TableHeaderCell(c, invoiceLabel).Grow(0).Basis(100)
		components.TableHeaderCell(c, status)
		components.TableHeaderCell(c, method)
		ui.Row(c).AlignItems(ui.Center).Height(40).PaddingX(8).Shrink(0).Grow(1).
			Justify(ui.End).Children(func() {
			ui.Text(c, amount).SingleLine().FontSize(14).FontWeight(500).
				FixedLineHeight(20).TextColor(tk.Foreground)
		})
	})
}

// invoiceRow draws one body row: the id in the medium weight, the amount
// right-aligned.
func invoiceRow(c *ui.Context, in invoice, status, method string) {
	tk := theme.TokensOf(c)
	components.TableRow(c, func() {
		components.TableCellElement(c, func() {
			ui.Text(c, in.id).SingleLine().FontSize(14).FontWeight(500).
				FixedLineHeight(20).TextColor(tk.Foreground)
		}).Grow(0).Basis(100)
		components.TableCell(c, status)
		components.TableCell(c, method)
		components.TableCellElement(c, func() {
			ui.Text(c, in.amount).FontSize(14).FixedLineHeight(20).FillWidth().
				TextAlign(ui.End).TextColor(tk.Foreground)
		})
	})
}

// totalRow draws the footer: the label spans three columns as colSpan={3}.
func totalRow(c *ui.Context, total, amount string) {
	tk := theme.TokensOf(c)
	components.TableFooter(c, func() {
		components.TableCellElement(c, func() {
			ui.Text(c, total).FontSize(14).FontWeight(500).FixedLineHeight(20).
				TextColor(tk.Foreground)
		}).Grow(3)
		components.TableCellElement(c, func() {
			ui.Text(c, amount).FontSize(14).FontWeight(500).FixedLineHeight(20).
				FillWidth().TextAlign(ui.End).TextColor(tk.Foreground)
		})
	})
}

func Demo(c *ui.Context) {
	ui.Column(c).Children(func() {
		components.Table(c, components.TableProps{Width: 560}, func() {
			components.TableHeader(c, func() {
				invoiceHead(c, "Invoice", "Status", "Method", "Amount")
			})
			components.TableBody(c, func() {
				for _, in := range invoices {
					invoiceRow(c, in, in.status, in.method)
				}
			})
			totalRow(c, "Total", "$2,500.00")
		})
		components.TableCaption(c, "A list of your recent invoices.")
	})
}

// FooterExample is the hero over three invoices, showing the totals row.
func FooterExample(c *ui.Context) {
	ui.Column(c).Children(func() {
		components.Table(c, components.TableProps{Width: 560}, func() {
			components.TableHeader(c, func() {
				invoiceHead(c, "Invoice", "Status", "Method", "Amount")
			})
			components.TableBody(c, func() {
				for _, in := range invoices[:3] {
					invoiceRow(c, in, in.status, in.method)
				}
			})
			totalRow(c, "Total", "$2,500.00")
		})
		components.TableCaption(c, "A list of your recent invoices.")
	})
}

var moreIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))

var products = [3][2]string{
	{"Wireless Mouse", "$29.99"},
	{"Mechanical Keyboard", "$129.99"},
	{"USB-C Hub", "$49.99"},
}

var actionsOpen [3]bool

// rowMenu is the ghost icon button opening Edit / Duplicate / Delete,
// aligned to the cell's end as align="end".
func rowMenu(c *ui.Context, i int) {
	b := components.Button(c, "", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
		Icon: moreIcon, Title: "Open menu",
	})
	components.DropdownMenu(c, b, &actionsOpen[i], components.DropdownMenuProps{AlignEnd: true}, func() {
		if _, picked := components.DropdownMenuItem(c, "Edit", components.DropdownMenuItemProps{}); picked {
			actionsOpen[i] = false
		}
		if _, picked := components.DropdownMenuItem(c, "Duplicate", components.DropdownMenuItemProps{}); picked {
			actionsOpen[i] = false
		}
		components.DropdownMenuSeparator(c)
		if _, picked := components.DropdownMenuItem(c, "Delete", components.DropdownMenuItemProps{Destructive: true}); picked {
			actionsOpen[i] = false
		}
	})
}

// Actions shows a per-row dropdown menu behind a ghost icon button.
func Actions(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.Table(c, components.TableProps{Width: 560}, func() {
		components.TableHeader(c, func() {
			components.TableRow(c, func() {
				components.TableHeaderCell(c, "Product")
				components.TableHeaderCell(c, "Price")
				ui.Row(c).AlignItems(ui.Center).Height(40).PaddingX(8).Shrink(0).Grow(1).
					Justify(ui.End).Children(func() {
					ui.Text(c, "Actions").SingleLine().FontSize(14).FontWeight(500).
						FixedLineHeight(20).TextColor(tk.Foreground)
				})
			})
		})
		components.TableBody(c, func() {
			for i, p := range products {
				i, p := i, p
				components.TableRow(c, func() {
					components.TableCellElement(c, func() {
						ui.Text(c, p[0]).SingleLine().FontSize(14).FontWeight(500).
							FixedLineHeight(20).TextColor(tk.Foreground)
					})
					components.TableCell(c, p[1])
					components.TableCellElement(c, func() {
						ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
							rowMenu(c, i)
						})
					})
				})
			}
		})
	})
}

// RTL lays the hero out right to left with Arabic labels.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		status := map[string]string{"Paid": "مدفوع", "Pending": "قيد الانتظار", "Unpaid": "غير مدفوع"}
		method := map[string]string{"Credit Card": "بطاقة ائتمانية", "PayPal": "PayPal", "Bank Transfer": "تحويل بنكي"}
		ui.Column(c).Children(func() {
			components.Table(c, components.TableProps{Width: 560}, func() {
				components.TableHeader(c, func() {
					invoiceHead(c, "الفاتورة", "الحالة", "الطريقة", "المبلغ")
				})
				components.TableBody(c, func() {
					for _, in := range invoices {
						invoiceRow(c, in, status[in.status], method[in.method])
					}
				})
				totalRow(c, "المجموع", "$2,500.00")
			})
			components.TableCaption(c, "قائمة بفواتيرك الأخيرة.")
		})
	})
}
