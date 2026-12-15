package navigationmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	docs, guides bool
	last         = -1
)

var (
	book = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H19a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H6.5a1 1 0 0 1 0-5H20"/></svg>`))
	code = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/></svg>`))
)

func Demo(c *ui.Context) {
	if _, chosen := components.NavigationMenu(c, []components.NavigationMenuItem{
		{Label: "Docs", Open: &docs, Panel: func() {
			ui.Row(c).Gap(4).Padding(4).Width(420).Children(func() {
				components.NavigationMenuColumn(c, "Getting started", func() {
					components.NavigationMenuLink(c, book, "Introduction", "Run your first app.")
					components.NavigationMenuLink(c, code, "Installation", "Add the module.")
				})
				components.NavigationMenuColumn(c, "Components", func() {
					components.NavigationMenuLink(c, book, "Button", "Six variants, eight sizes.")
					components.NavigationMenuLink(c, code, "Dialog", "A modal over the page.")
				})
			})
		}},
		{Label: "Guides", Open: &guides, Panel: func() {
			ui.Column(c).Padding(4).Width(220).Children(func() {
				components.NavigationMenuLink(c, book, "Theming", "Colors, radii and type.")
				components.NavigationMenuLink(c, code, "Layout", "Rows, columns and gaps.")
			})
		}},
		{Label: "Blog"},
	}); chosen >= 0 {
		last = chosen
	}
}
