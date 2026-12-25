package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	menuOpen = ui.NewSignal(false)
	subOpen  = ui.NewSignal(false)
	label    = ui.NewSignal("personal")
)

func Demo() {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	ui.Watch(menuOpen.Get, func(open, _ bool) {
		if !open {
			subOpen.Set(false)
		}
	})
	components.ButtonGroup(components.ButtonGroupProps{Items: items, Title: "Message actions"}, func() {
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowLeft, Title: "Go Back"})
		})
		inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(components.ButtonGroupProps{Items: inner}, func() {
			components.ButtonGroupStyleItem(components.Button("Archive", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner)
			components.ButtonGroupStyleItem(components.Button("Report", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, inner)
		})
		inner2 := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(components.ButtonGroupProps{Items: inner2}, func() {
			components.ButtonGroupStyleItem(components.Button("Snooze", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner2)
			trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: more, Title: "More Options"})
			components.ButtonGroupStyleItem(trigger, 1, components.ButtonGroupHorizontal, inner2)
			components.DropdownMenu(trigger, menuOpen, components.DropdownMenuProps{Width: 160, AlignEnd: true}, func() {
				components.DropdownMenuItem("Mark as Read", components.DropdownMenuItemProps{Icon: mailCheck})
				components.DropdownMenuItem("Archive", components.DropdownMenuItemProps{Icon: archive})
				components.DropdownMenuSeparator()
				components.DropdownMenuItem("Snooze", components.DropdownMenuItemProps{Icon: clock})
				components.DropdownMenuItem("Add to Calendar", components.DropdownMenuItemProps{Icon: calendarPlus})
				components.DropdownMenuItem("Add to List", components.DropdownMenuItemProps{Icon: listFilter})
				components.DropdownMenuSubMenu("Label As...", subOpen, func() {
					for _, v := range []struct{ value, text string }{
						{"personal", "Personal"}, {"work", "Work"}, {"other", "Other"},
					} {
						v := v
						components.DropdownMenuCheckItem(v.text, func() bool { return label.Get() == v.value }).OnClick(func() {
							label.Set(v.value)
						})
					}
				})
				components.DropdownMenuSeparator()
				components.DropdownMenuItem("Trash", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
			})
		})
	})
}
