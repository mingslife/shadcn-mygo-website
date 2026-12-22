package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Rounded(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		// The returned element keeps its handle: chain a full radius on it.
		components.Button(c, "Get Started", components.ButtonProps{}).Radius(999)
		components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowUp}).Radius(999)
	})
}