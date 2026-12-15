package marker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	info  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))
	check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.801 10A10 10 0 1 1 17 3.335"/><path d="m9 11 3 3L22 4"/></svg>`))
)

// Demo shows the three markers stacked.
func Demo(c *ui.Context) {
	ui.Column(c).Gap(16).Width(360).Children(func() {
		components.Marker(c, components.MarkerDefault, func() {
			components.MarkerIcon(c, info)
			components.MarkerContent(c, "This field is required.")
		})
		components.Marker(c, components.MarkerSeparator, func() {
			components.MarkerContent(c, "OR")
		})
		components.Marker(c, components.MarkerBorder, func() {
			components.MarkerIcon(c, check)
			components.MarkerContent(c, "Verified account")
		})
	})
}
