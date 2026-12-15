package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Split(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(false), components.ButtonGroupButton(false)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.Button(c, "Button", components.ButtonProps{Variant: components.ButtonSecondary}), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupSeparator(c, components.ButtonGroupVertical)
		components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"}), 1, components.ButtonGroupHorizontal, items)
	})
}
