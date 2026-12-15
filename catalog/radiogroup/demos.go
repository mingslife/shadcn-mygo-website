package radiogroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var density = "default"

func Demo(c *ui.Context) {
	// A left-aligned column: the preview centers its child, so give it a
	// box and start the group at its left edge.
	ui.Row(c).Width(180).Children(func() {
		components.RadioGroup(c, func() {
			components.RadioGroupItem(c, &density, "default", "Default", components.RadioGroupProps{})
			components.RadioGroupItem(c, &density, "comfortable", "Comfortable", components.RadioGroupProps{})
			components.RadioGroupItem(c, &density, "compact", "Compact", components.RadioGroupProps{})
		})
	})
}
