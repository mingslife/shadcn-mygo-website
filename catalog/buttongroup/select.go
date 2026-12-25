package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	currency = ui.NewSignal("$")
	amount   = ui.NewSignal("")
)

func SelectDemo() {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(components.ButtonGroupProps{Items: inner}, func() {
			// w-fit inside the group: "$ " plus the chevron, 50 wide.
			sel := components.Select(currency, components.SelectProps{
				Options: []string{"$", "€", "£"},
				Labels:  []string{"US Dollar", "Euro", "British Pound"},
				Width:   50, Title: "Currency",
			})
			sel.Style(s.Font("Geist Mono"))
			components.ButtonGroupStyleItem(sel, 0, components.ButtonGroupHorizontal, inner)
			components.ButtonGroupStyleItem(components.Input(amount, components.InputProps{Placeholder: "10.00"}).Style(s.Width(192)), 1, components.ButtonGroupHorizontal, inner)
		})
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowRight, Title: "Send"})
		})
	})
}
