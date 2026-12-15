package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Orientation(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Orientation: components.ButtonGroupVertical, Items: items, Title: "Media controls"}, func() {
		components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Zoom in"}), 0, components.ButtonGroupVertical, items)
		components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: minus, Title: "Zoom out"}), 1, components.ButtonGroupVertical, items)
	})
}
