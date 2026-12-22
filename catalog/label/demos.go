package label

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var accept, rtlAccept bool

// Demo is the docs' pair: a checkbox with its label bound by htmlFor.
func Demo(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		box := components.Checkbox(c, &accept, components.CheckboxProps{Title: "Accept terms"})
		lbl := components.Label(c, "Accept terms and conditions", components.LabelProps{})
		components.LabelFor(lbl, box)
	})
}

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Row(c).Gap(8).Center().Children(func() {
			box := components.Checkbox(c, &rtlAccept, components.CheckboxProps{Title: "قبول الشروط"})
			lbl := components.Label(c, "قبول الشروط والأحكام", components.LabelProps{})
			components.LabelFor(lbl, box)
		})
	})
}
