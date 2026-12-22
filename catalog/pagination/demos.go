package pagination

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// Demo is the docs hero: Previous, 1, 2 (active), 3, an ellipsis and Next.
func Demo(c *ui.Context) {
	components.PaginationRoot(c, func() {
		components.PaginationContent(c, func() {
			components.PaginationItem(c, func() {
				components.PaginationPrevious(c, "Previous")
			})
			components.PaginationItem(c, func() {
				components.PaginationLink(c, "1", components.PaginationLinkProps{})
			})
			components.PaginationItem(c, func() {
				components.PaginationLink(c, "2", components.PaginationLinkProps{Active: true})
			})
			components.PaginationItem(c, func() {
				components.PaginationLink(c, "3", components.PaginationLinkProps{})
			})
			components.PaginationItem(c, func() {
				components.PaginationEllipsis(c)
			})
			components.PaginationItem(c, func() {
				components.PaginationNext(c, "Next")
			})
		})
	})
}

// Simple shows page numbers alone, with no Previous or Next.
func Simple(c *ui.Context) {
	components.PaginationRoot(c, func() {
		components.PaginationContent(c, func() {
			for _, label := range []string{"1", "2", "3", "4", "5"} {
				label := label
				components.PaginationItem(c, func() {
					components.PaginationLink(c, label, components.PaginationLinkProps{Active: label == "2"})
				})
			}
		})
	})
}

var rowsPerPage = "25"

// IconsOnly shows Previous and Next alone, beside a rows-per-page selector,
// as a data table's footer.
func IconsOnly(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			lbl := components.FieldLabel(c, "Rows per page", false)
			sel := components.Select(c, &rowsPerPage, components.SelectProps{
				Options: []string{"10", "25", "50", "100"},
				Width:   80,
			})
			components.LabelFor(lbl, sel)
		})
		components.PaginationRoot(c, func() {
			components.PaginationContent(c, func() {
				components.PaginationItem(c, func() {
					components.PaginationPrevious(c, "Previous")
				})
				components.PaginationItem(c, func() {
					components.PaginationNext(c, "Next")
				})
			})
		})
	})
}

// RTL lays the pagination out right to left, with Arabic labels and numerals.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.PaginationRoot(c, func() {
			components.PaginationContent(c, func() {
				components.PaginationItem(c, func() {
					components.PaginationPrevious(c, "السابق")
				})
				components.PaginationItem(c, func() {
					components.PaginationLink(c, "١", components.PaginationLinkProps{})
				})
				components.PaginationItem(c, func() {
					components.PaginationLink(c, "٢", components.PaginationLinkProps{Active: true})
				})
				components.PaginationItem(c, func() {
					components.PaginationLink(c, "٣", components.PaginationLinkProps{})
				})
				components.PaginationItem(c, func() {
					components.PaginationEllipsis(c)
				})
				components.PaginationItem(c, func() {
					components.PaginationNext(c, "التالي")
				})
			})
		})
	})
}
