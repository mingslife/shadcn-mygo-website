package popover

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool
var width, height string

func Demo(c *ui.Context) {
	b := components.Button(c, "Open popover", components.ButtonProps{Variant: components.ButtonOutline, Title: "Open popover"})
	components.Popover(c, b, &open, components.PopoverProps{Width: 280}, func() {
		ui.Column(c).Gap(12).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				components.Small(c, "Dimensions")
				components.Muted(c, "Set the dimensions for the layer.")
			})
			ui.Column(c).Gap(8).Children(func() {
				components.Label(c, "Width", components.LabelProps{})
				components.Input(c, &width, components.InputProps{Placeholder: "100%"}).FillWidth()
				components.Label(c, "Height", components.LabelProps{})
				components.Input(c, &height, components.InputProps{Placeholder: "25px"}).FillWidth()
			})
		})
	})
}
