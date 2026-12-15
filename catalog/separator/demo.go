package separator

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	ui.Column(c).Gap(12).Width(280).Children(func() {
		components.H4(c, "MyGO Docs")
		components.Muted(c, "Native UI components in pure Go.")
		components.Separator(c, components.SeparatorHorizontal)
		ui.Row(c).Gap(12).Height(20).Center().Children(func() {
			components.Small(c, "Docs")
			components.Separator(c, components.SeparatorVertical)
			components.Small(c, "Components")
			components.Separator(c, components.SeparatorVertical)
			components.Small(c, "Examples")
		})
	})
}
