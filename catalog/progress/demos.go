package progress

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var value = 33.0

func Demo(c *ui.Context) {
	components.Progress(c, 66).Width(320)
}

func Animated(c *ui.Context) {
	ui.Column(c).Gap(16).Width(320).Children(func() {
		components.Progress(c, value).FillWidth()
		if components.Button(c, "+10%", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).Clicked() {
			value += 10
			if value > 100 {
				value = 0
			}
		}
	})
}
