package switchui

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var airplane, small bool

func Demo(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		track := components.Switch(c, &airplane, components.SwitchProps{Title: "Airplane Mode"})
		components.LabelFor(components.Label(c, "Airplane Mode", components.LabelProps{}), track)
	})
}

func Small(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		track := components.Switch(c, &small, components.SwitchProps{Size: components.SwitchSmall, Title: "Notifications"})
		components.LabelFor(components.Label(c, "Notifications", components.LabelProps{}), track)
	})
}
