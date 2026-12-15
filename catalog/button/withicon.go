package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func WithIcon(c *ui.Context) {
	ui.Row(c).Gap(16).Children(func() {
		components.Button(c, "New Branch", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Icon: gitBranch})
		components.Button(c, "Fork", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Icon: gitFork})
	})
}
