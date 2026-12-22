package buttongroup

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Separator() {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(false), components.ButtonGroupButton(false)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.Button("Copy", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupSeparator(components.ButtonGroupVertical)
		components.ButtonGroupStyleItem(components.Button("Paste", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}), 1, components.ButtonGroupHorizontal, items)
	})
}
