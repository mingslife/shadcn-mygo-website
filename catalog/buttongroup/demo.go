package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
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
			components.ButtonGroupStyleItem(c, components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: more, Title: "More Options"}), 1, components.ButtonGroupHorizontal, inner2)
		})
	})
}
