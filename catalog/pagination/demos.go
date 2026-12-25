package pagination

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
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
	ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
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

var rtlLanguage = ui.NewSignal("Arabic (العربية)")

// RTL demonstrates pagination in Arabic, English and Hebrew.
func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(theme.TokensOf().Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(rtlLanguage, components.SelectProps{
				Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
				Width:   144, Title: "Language",
			})
		})
		ui.Dynamic(func() {
			language := rtlLanguage.Get()
			prev, next, numbers := "Previous", "Next", []string{"1", "2", "3"}
			dir := components.DirectionLeftToRight
			switch language {
			case "Arabic (العربية)":
				prev, next, numbers = "السابق", "التالي", []string{"١", "٢", "٣"}
				dir = components.DirectionRightToLeft
			case "Hebrew (עברית)":
				prev, next = "הקודם", "הבא"
				dir = components.DirectionRightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					components.PaginationRoot(func() {
						components.PaginationContent(func() {
							components.PaginationItem(func() { components.PaginationPrevious(prev) })
							for i, number := range numbers {
								components.PaginationItem(func() {
									components.PaginationLink(number, components.PaginationLinkProps{Active: i == 1})
								})
							}
							components.PaginationItem(func() { components.PaginationEllipsis() })
							components.PaginationItem(func() { components.PaginationNext(next) })
						})
					})
				})
			}).Style(s.Width(s.Fill), s.Grow(1))
		})
	})
}
