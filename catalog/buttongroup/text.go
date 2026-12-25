package buttongroup

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Text() {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupTextItem, Bordered: true}, components.ButtonGroupButton(true)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.ButtonGroupText("https://"), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupStyleItem(components.Button("Copy URL", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
	})
}
