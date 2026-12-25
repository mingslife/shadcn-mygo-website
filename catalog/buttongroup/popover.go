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
		// The docs' outline Copilot button holds the icon without data-icon,
		// so the padding stays px-2.5 on both sides.
		components.ButtonGroupStyleItem(components.Button("Copilot", components.ButtonProps{Variant: components.ButtonOutline, Icon: bot}).Style(s.Padding(0, 10, 0, 10)), 0, components.ButtonGroupHorizontal, items)
		trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: chevronDown, Title: "Open Popover"})
		components.ButtonGroupStyleItem(trigger, 1, components.ButtonGroupHorizontal, items)
		// rounded-xl (14) p-2.5: the docs override the popover's rounded-lg.
		components.Popover(trigger, copilotOpen, components.PopoverProps{Align: s.End, Width: 288, Radius: 14, Padding: 10}, func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("Start a new task with Copilot").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
				ui.Text("Describe your task in natural language.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
			ui.Column().Style(s.Gap(8)).Children(func() {
				components.Textarea(task, components.TextareaProps{Placeholder: "I need to..."})
				ui.Text("Copilot will open a pull request for review.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
		})
	})
}
