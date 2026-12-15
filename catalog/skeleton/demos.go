package skeleton

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	ui.Row(c).Gap(12).Center().Children(func() {
		components.Skeleton(c).Size(48, 48).Radius(999)
		ui.Column(c).Gap(8).Children(func() {
			components.Skeleton(c).Size(220, 14)
			components.Skeleton(c).Size(160, 14)
		})
	})
}

func Card(c *ui.Context) {
	ui.Column(c).Gap(12).Width(240).Children(func() {
		components.Skeleton(c).Size(240, 120).Radius(12)
		components.Skeleton(c).Size(160, 14)
		components.Skeleton(c).Size(200, 14)
	})
}
