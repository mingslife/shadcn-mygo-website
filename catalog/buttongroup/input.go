package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var searchQuery string

func Input(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.Input(c, &searchQuery, components.InputProps{Placeholder: "Search..."}).Width(220), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: search, Title: "Search"}), 1, components.ButtonGroupHorizontal, items)
	})
}