package inputgroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var search, amount, url string

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

var linkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>`))

func Demo(c *ui.Context) {
	components.InputGroup(c, &search, components.InputGroupProps{
		Width:       320,
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(c, searchIcon) },
	})
}

func Addons(c *ui.Context) {
	ui.Column(c).Gap(12).Children(func() {
		components.InputGroup(c, &url, components.InputGroupProps{
			Width:       320,
			Placeholder: "example.com",
			Start:       func() { components.InputGroupText(c, "https://") },
		})
		components.InputGroup(c, &amount, components.InputGroupProps{
			Width:       320,
			Placeholder: "0.00",
			Start:       func() { components.InputGroupText(c, "$") },
			End:         func() { components.InputGroupText(c, "USD") },
		})
		components.InputGroup(c, &url, components.InputGroupProps{
			Width:       320,
			Placeholder: "https://example.com",
			Start:       func() { components.InputGroupIcon(c, linkIcon) },
		})
	})
}
