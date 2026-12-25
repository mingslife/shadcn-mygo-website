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
		components.ButtonGroupStyleItem(components.Input(searchQuery, components.InputProps{Placeholder: "Search..."}).Style(s.Width(192)), 0, components.ButtonGroupHorizontal, items)
		// The docs' outline Button holds the icon without data-icon, so the
		// padding stays px-2.5 on both sides (37 wide).
		components.ButtonGroupStyleItem(components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Icon: search, Title: "Search"}).Style(s.Padding(0, 10, 0, 10)), 1, components.ButtonGroupHorizontal, items)
	})
}
