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
}

func statusBadge(c *ui.Context, status string) {
	variant := components.BadgeOutline
	if status == "Paid" {
		variant = components.BadgeSecondary
	}
	components.Badge(c, status, components.BadgeProps{Variant: variant})
}

func Demo(c *ui.Context) {
	ui.Column(c).Children(func() {
		components.Table(c, components.TableProps{Width: 560}, func() {
			components.TableHeader(c, func() {
				components.TableRow(c, func() {
					components.TableHeaderCell(c, "Invoice")
					components.TableHeaderCell(c, "Status")
					components.TableHeaderCell(c, "Method")
					components.TableHeaderCell(c, "Amount")
				})
			})
			components.TableBody(c, func() {
				for _, in := range invoices {
					in := in
					components.TableRow(c, func() {
						components.TableCell(c, in.id)
						components.TableCellElement(c, func() {
							// The badge keeps its own width, as inline content.
							ui.Row(c).Children(func() { statusBadge(c, in.status) })
						})
						components.TableCell(c, in.method)
						components.TableCellElement(c, func() {
							ui.Text(c, in.amount).FontSize(14).FillWidth().
								TextAlign(ui.End).
								TextColor(theme.TokensOf(c).Foreground)
						})
					})
				}
			})
			components.TableFooter(c, func() {
				components.TableCellElement(c, func() {
					ui.Text(c, "Total").FontSize(14).FontWeight(500).
						TextColor(theme.TokensOf(c).Foreground)
				})
				components.TableCellElement(c, func() {
					ui.Text(c, "$1,750.00").FontSize(14).FontWeight(500).FillWidth().
						TextAlign(ui.End).TextColor(theme.TokensOf(c).Foreground)
				})
			})
		})
		components.TableCaption(c, "A list of your recent invoices.")
	})
}

// Selected fills a row, as a chosen one.
func Selected(c *ui.Context) {
	ui.Column(c).Children(func() {
		components.Table(c, components.TableProps{Width: 480}, func() {
			components.TableHeader(c, func() {
				components.TableRow(c, func() {
					components.TableHeaderCell(c, "Invoice")
					components.TableHeaderCell(c, "Status")
				})
			})
			components.TableBody(c, func() {
				for i, in := range invoices[:3] {
					in := in
					components.TableSelectedRow(c, i == 1, func() {
						components.TableCell(c, in.id)
						components.TableCell(c, in.status)
					})
				}
			})
		})
	})
}
