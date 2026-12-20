package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	currency = "$"
	amount   string
)

func SelectDemo(c *ui.Context) {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		components.ButtonGroup(c, components.ButtonGroupProps{Items: inner}, func() {
			sel := components.Select(c, &currency, components.SelectProps{
				Options: []string{"$", "€", "£"},
				Labels:  []string{"US Dollar", "Euro", "British Pound"},
				Width:   64, Title: "Currency",
			})
			sel.Font("Geist Mono")
			components.ButtonGroupStyleItem(c, sel, 0, components.ButtonGroupHorizontal, inner)
			components.ButtonGroupStyleItem(c, components.Input(c, &amount, components.InputProps{Placeholder: "10.00"}).Width(160), 1, components.ButtonGroupHorizontal, inner)
		})
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowRight, Title: "Send"})
		})
	})
}