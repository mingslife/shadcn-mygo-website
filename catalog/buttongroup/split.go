package buttongroup

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Split() {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(false), components.ButtonGroupButton(false)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.Button("Button", components.ButtonProps{Variant: components.ButtonSecondary}), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupSeparator(components.ButtonGroupVertical)
		components.ButtonGroupStyleItem(components.Button("", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"}), 1, components.ButtonGroupHorizontal, items)
	})
}
