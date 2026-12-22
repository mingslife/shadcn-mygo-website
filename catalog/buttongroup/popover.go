package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	copilotOpen = ui.NewSignal(false)
	task        = ui.NewSignal("")
)

func PopoverDemo() {
	tk := theme.TokensOf()
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroupStyleItem(components.Button("Copilot", components.ButtonProps{Variant: components.ButtonOutline, Icon: bot}), 0, components.ButtonGroupHorizontal, items)
		trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: chevronDown, Title: "Open Popover"})
		components.ButtonGroupStyleItem(trigger, 1, components.ButtonGroupHorizontal, items)
		components.Popover(trigger, copilotOpen, components.PopoverProps{Align: s.End, Width: 288, Radius: 12, Padding: 16}, func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("Start a new task with Copilot").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
				ui.Text("Describe your task in natural language.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
			ui.Column().Style(s.Gap(6)).Children(func() {
				components.Textarea(task, components.TextareaProps{Placeholder: "I need to..."})
				ui.Text("Copilot will open a pull request for review.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
		})
	})
}
