package buttongroup

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Size() {
	ui.Column().Style(style.Gap(32)).Children(func() {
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
			components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
				for i, label := range []string{s.label, "Button", "Group"} {
					components.ButtonGroupStyleItem(components.Button(label, components.ButtonProps{Variant: components.ButtonOutline, Size: s.size}), i, components.ButtonGroupHorizontal, items)
				}
				components.ButtonGroupStyleItem(components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: s.icon, Icon: plus, Title: "Add"}), 3, components.ButtonGroupHorizontal, items)
			})
		}
	})
}
