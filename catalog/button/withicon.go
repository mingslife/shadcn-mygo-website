package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func WithIcon(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Button(c, "New Branch", components.ButtonProps{Variant: components.ButtonOutline, Icon: gitBranch})
		components.Button(c, "Fork", components.ButtonProps{Variant: components.ButtonOutline, Icon: gitFork, IconEnd: true})
	})
}