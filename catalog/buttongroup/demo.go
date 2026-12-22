package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	menuOpen bool
	subOpen  bool
	label    = "personal"
)

func Demo(c *ui.Context) {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items, Title: "Message actions"}, func() {
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowLeft, Title: "Go Back"})
		})
		inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(c, components.ButtonGroupProps{Items: inner}, func() {
			components.ButtonGroupStyleItem(c, components.Button(c, "Archive", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner)
			components.ButtonGroupStyleItem(c, components.Button(c, "Report", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, inner)
		})
		inner2 := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(c, components.ButtonGroupProps{Items: inner2}, func() {
			components.ButtonGroupStyleItem(c, components.Button(c, "Snooze", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner2)
			trigger := components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: more, Title: "More Options"})
			components.ButtonGroupStyleItem(c, trigger, 1, components.ButtonGroupHorizontal, inner2)
			components.DropdownMenu(c, trigger, &menuOpen, components.DropdownMenuProps{Width: 160, AlignEnd: true}, func() {
				components.DropdownMenuItem(c, "Mark as Read", components.DropdownMenuItemProps{Icon: mailCheck})
				components.DropdownMenuItem(c, "Archive", components.DropdownMenuItemProps{Icon: archive})
				components.DropdownMenuSeparator(c)
				components.DropdownMenuItem(c, "Snooze", components.DropdownMenuItemProps{Icon: clock})
				components.DropdownMenuItem(c, "Add to Calendar", components.DropdownMenuItemProps{Icon: calendarPlus})
				components.DropdownMenuItem(c, "Add to List", components.DropdownMenuItemProps{Icon: listFilter})
				components.DropdownMenuSubMenu(c, "Label As...", &subOpen, func() {
					for _, v := range []struct{ value, text string }{
						{"personal", "Personal"}, {"work", "Work"}, {"other", "Other"},
					} {
						v := v
						if _, picked := components.DropdownMenuCheckItem(c, v.text, label == v.value); picked {
							label = v.value
						}
					}
				})
				components.DropdownMenuSeparator(c)
				components.DropdownMenuItem(c, "Trash", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
			})
			// A closed menu forgets its submenu, as a fresh open starts shut.
			if !menuOpen {
				subOpen = false
			}
		})
	})
}