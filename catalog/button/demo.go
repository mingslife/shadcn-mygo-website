package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		components.Button(c, "Button", components.ButtonProps{Variant: components.ButtonOutline})
		components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Submit"})
	})
}