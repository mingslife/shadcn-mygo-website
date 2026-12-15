package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Size(c *ui.Context) {
	ui.Column(c).Gap(24).Children(func() {
		for _, s := range []struct {
			label string
			size  components.ButtonSize
			icon  components.ButtonSize
		}{
			{"Small", components.ButtonSizeSM, components.ButtonSizeIconSM},
			{"Default", components.ButtonSizeDefault, components.ButtonSizeIcon},
			{"Large", components.ButtonSizeLG, components.ButtonSizeIconLG},
		} {
			items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true), components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
			components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
				for i, label := range []string{s.label, "Button", "Group"} {
					components.ButtonGroupStyleItem(c, components.Button(c, label, components.ButtonProps{Variant: components.ButtonOutline, Size: s.size}), i, components.ButtonGroupHorizontal, items)
				}
				components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: s.icon, Icon: plus, Title: "Add"}), 3, components.ButtonGroupHorizontal, items)
			})
		}
	})
}
