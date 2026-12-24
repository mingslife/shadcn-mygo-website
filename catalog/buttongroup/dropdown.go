package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var followMenu = ui.NewSignal(false)

func Dropdown() {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.Button("Follow", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, items)
		trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Icon: chevronDown, Title: "More Options"})
		components.ButtonGroupStyleItem(trigger, 1, components.ButtonGroupHorizontal, items)
		components.DropdownMenu(trigger, followMenu, components.DropdownMenuProps{Width: 176, AlignEnd: true}, func() {
			components.DropdownMenuItem("Mute Conversation", components.DropdownMenuItemProps{Icon: volumeOff})
			components.DropdownMenuItem("Mark as Read", components.DropdownMenuItemProps{Icon: check})
			components.DropdownMenuItem("Report Conversation", components.DropdownMenuItemProps{Icon: alertTriangle})
			components.DropdownMenuItem("Block User", components.DropdownMenuItemProps{Icon: userRoundX})
			components.DropdownMenuItem("Share Conversation", components.DropdownMenuItemProps{Icon: share})
			components.DropdownMenuItem("Copy Conversation", components.DropdownMenuItemProps{Icon: copy})
			components.DropdownMenuSeparator()
			components.DropdownMenuItem("Delete Conversation", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
		})
	})
}
