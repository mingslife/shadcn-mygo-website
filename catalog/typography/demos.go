package typography

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	ui.Column(c).Gap(16).Width(480).Children(func() {
		components.H1(c, "The art of simplicity")
		components.Lead(c, "Design is not just what it looks like. Design is how it works.")
		components.P(c, "Good design is as little design as possible. Less, but better — because it concentrates on the essential aspects, and the products are not burdened with non-essentials.")
		components.Blockquote(c, "Simplicity is the ultimate sophistication.")
		ui.Row(c).Gap(6).Center().Children(func() {
			components.P(c, "Use")
			components.InlineCode(c, "go get")
			components.P(c, "to install.")
		})
	})
}

func Headings(c *ui.Context) {
	ui.Column(c).Gap(12).Children(func() {
		components.H1(c, "Heading 1")
		components.H2(c, "Heading 2")
		components.H3(c, "Heading 3")
		components.H4(c, "Heading 4")
		components.H5(c, "Heading 5")
		components.H6(c, "Heading 6")
	})
}

func Text(c *ui.Context) {
	ui.Column(c).Gap(10).Children(func() {
		components.Large(c, "Large text")
		components.P(c, "Default paragraph text")
		components.Small(c, "Small text")
		components.Muted(c, "Muted text")
	})
}
