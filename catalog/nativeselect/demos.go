package nativeselect

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var small = "small"
var theme = "system"

func Demo(c *ui.Context) {
	ui.Column(c).Gap(16).Children(func() {
		components.NativeSelect(c, &small, []string{"small", "medium", "large"}, components.NativeSelectProps{Title: "Size"})
		ui.Column(c).Gap(8).Children(func() {
			components.RadioGroup(c, func() {
				components.RadioGroupItem(c, &theme, "light", "Light", components.RadioGroupProps{})
				components.RadioGroupItem(c, &theme, "dark", "Dark", components.RadioGroupProps{})
				components.RadioGroupItem(c, &theme, "system", "System", components.RadioGroupProps{})
			})
		})
	})
}
