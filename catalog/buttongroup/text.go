package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Text(c *ui.Context) {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupTextItem, Bordered: true}, components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.ButtonGroupText(c, "https://"), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupStyleItem(c, components.Button(c, "Copy URL", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
	})
}
