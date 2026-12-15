package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Separator(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(false), components.ButtonGroupButton(false)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.Button(c, "Copy", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupSeparator(c, components.ButtonGroupVertical)
		components.ButtonGroupStyleItem(c, components.Button(c, "Paste", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}), 1, components.ButtonGroupHorizontal, items)
	})
}
