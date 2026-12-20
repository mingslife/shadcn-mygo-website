package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var followMenu bool

func Dropdown(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.Button(c, "Follow", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, items)
		trigger := components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Icon: chevronDown, Title: "More Options"})
		components.ButtonGroupStyleItem(c, trigger, 1, components.ButtonGroupHorizontal, items)
		components.DropdownMenu(c, trigger, &followMenu, components.DropdownMenuProps{Width: 200, AlignEnd: true}, func() {
			components.DropdownMenuItem(c, "Mute Conversation", components.DropdownMenuItemProps{Icon: volumeOff})
			components.DropdownMenuItem(c, "Mark as Read", components.DropdownMenuItemProps{Icon: check})
			components.DropdownMenuItem(c, "Report Conversation", components.DropdownMenuItemProps{Icon: alertTriangle})
			components.DropdownMenuItem(c, "Block User", components.DropdownMenuItemProps{Icon: userRoundX})
			components.DropdownMenuItem(c, "Share Conversation", components.DropdownMenuItemProps{Icon: share})
			components.DropdownMenuItem(c, "Copy Conversation", components.DropdownMenuItemProps{Icon: copy})
			components.DropdownMenuSeparator(c)
			components.DropdownMenuItem(c, "Delete Conversation", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
		})
	})
}