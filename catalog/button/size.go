package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Size(c *ui.Context) {
	ui.Row(c).Gap(16).Children(func() {
		components.Button(c, "Extra Small", components.ButtonProps{Size: components.ButtonSizeXS})
		components.Button(c, "Small", components.ButtonProps{Size: components.ButtonSizeSM})
		components.Button(c, "Default", components.ButtonProps{})
		components.Button(c, "Large", components.ButtonProps{Size: components.ButtonSizeLG})
	})
}
