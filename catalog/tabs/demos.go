package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var selected int

func Demo(c *ui.Context) {
	ui.Column(c).Gap(16).Width(360).Children(func() {
		components.Tabs(c, &selected, []string{"Account", "Password"})
		if selected == 0 {
			components.Muted(c, "Make changes to your account here.")
		} else {
			components.Muted(c, "Change your password here.")
		}
	})
}
