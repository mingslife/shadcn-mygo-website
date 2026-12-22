package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var searchQuery = ui.NewSignal("")

func Input() {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.Input(searchQuery, components.InputProps{Placeholder: "Search..."}).Style(s.Width(220)), 0, components.ButtonGroupHorizontal, items)
		components.ButtonGroupStyleItem(components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: search, Title: "Search"}), 1, components.ButtonGroupHorizontal, items)
	})
}
