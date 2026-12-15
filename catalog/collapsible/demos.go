package collapsible

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool

func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Width(320).Children(func() {
		ui.Column(c).Gap(8).Width(280).Children(func() {
			components.Collapsible(c, &open, "Can I use this in my project?", func() {
				components.Muted(c, "Yes. Free to use for personal and commercial projects. No attribution required.")
			})
			ui.Column(c).Gap(4).Padding(8).Radius(8).Children(func() {
				components.Small(c, "@peduarte starred 3 repositories")
			})
		})
	})
}
