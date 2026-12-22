package pagination

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// Demo is the docs hero: Previous, 1, 2 (active), 3, an ellipsis and Next.
func Demo() {
	components.PaginationRoot(func() {
		components.PaginationContent(func() {
			components.PaginationItem(func() {
				components.PaginationPrevious("Previous")
			})
			components.PaginationItem(func() {
				components.PaginationLink("1", components.PaginationLinkProps{})
			})
			components.PaginationItem(func() {
				components.PaginationLink("2", components.PaginationLinkProps{Active: true})
			})
			components.PaginationItem(func() {
				components.PaginationLink("3", components.PaginationLinkProps{})
			})
			components.PaginationItem(func() {
				components.PaginationEllipsis()
			})
			components.PaginationItem(func() {
				components.PaginationNext("Next")
			})
		})
	})
}

// Simple shows page numbers alone, with no Previous or Next.
func Simple() {
	components.PaginationRoot(func() {
		components.PaginationContent(func() {
			for _, label := range []string{"1", "2", "3", "4", "5"} {
				label := label
				components.PaginationItem(func() {
					components.PaginationLink(label, components.PaginationLinkProps{Active: label == "2"})
				})
			}
		})
	})
}

var rowsPerPage = ui.NewSignal("25")

// IconsOnly shows Previous and Next alone, beside a rows-per-page selector,
// as a data table's footer.
func IconsOnly() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			lbl := components.FieldLabel("Rows per page", false)
			sel := components.Select(rowsPerPage, components.SelectProps{
				Options: []string{"10", "25", "50", "100"},
				Width:   80,
			})
			components.LabelFor(lbl, sel)
		})
		components.PaginationRoot(func() {
			components.PaginationContent(func() {
				components.PaginationItem(func() {
					components.PaginationPrevious("Previous")
				})
				components.PaginationItem(func() {
					components.PaginationNext("Next")
				})
			})
		})
	})
}

// RTL lays the pagination out right to left, with Arabic labels and numerals.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.PaginationRoot(func() {
			components.PaginationContent(func() {
				components.PaginationItem(func() {
					components.PaginationPrevious("السابق")
				})
				components.PaginationItem(func() {
					components.PaginationLink("١", components.PaginationLinkProps{})
				})
				components.PaginationItem(func() {
					components.PaginationLink("٢", components.PaginationLinkProps{Active: true})
				})
				components.PaginationItem(func() {
					components.PaginationLink("٣", components.PaginationLinkProps{})
				})
				components.PaginationItem(func() {
					components.PaginationEllipsis()
				})
				components.PaginationItem(func() {
					components.PaginationNext("التالي")
				})
			})
		})
	})
}
