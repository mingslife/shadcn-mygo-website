package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Spinner(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Button(c, "Generating", components.ButtonProps{Variant: components.ButtonOutline, Disabled: true, Spinner: true})
		components.Button(c, "Downloading", components.ButtonProps{Variant: components.ButtonSecondary, Disabled: true, Spinner: true, SpinnerEnd: true})
	})
}