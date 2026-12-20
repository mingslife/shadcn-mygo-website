package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	copilotOpen bool
	task        string
)

func PopoverDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(c, components.Button(c, "Copilot", components.ButtonProps{Variant: components.ButtonOutline, Icon: bot}), 0, components.ButtonGroupHorizontal, items)
		trigger := components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: chevronDown, Title: "Open Popover"})
		components.ButtonGroupStyleItem(c, trigger, 1, components.ButtonGroupHorizontal, items)
		components.Popover(c, trigger, &copilotOpen, components.PopoverProps{Align: ui.End, Width: 288, Radius: 12, Padding: 16}, func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "Start a new task with Copilot").FontSize(14).FontWeight(500).TextColor(tk.Foreground)
				ui.Text(c, "Describe your task in natural language.").FontSize(14).TextColor(tk.MutedForeground)
			})
			ui.Column(c).Gap(6).Children(func() {
				components.Textarea(c, &task, components.TextareaProps{Placeholder: "I need to..."})
				ui.Text(c, "Copilot will open a pull request for review.").FontSize(14).TextColor(tk.MutedForeground)
			})
		})
	})
}