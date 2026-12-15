package textarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var demoValue, plainValue, autoValue, fixedValue string

func Demo(c *ui.Context) {
	ui.Column(c).Gap(8).Width(320).Children(func() {
		label := components.Label(c, "Your message", components.LabelProps{})
		field := components.Textarea(c, &demoValue, components.TextareaProps{Placeholder: "Type your message here."})
		components.LabelFor(label, field)
		ui.Text(c, "Your message will be copied to the support team.").FontSize(13)
	})
}

func Plain(c *ui.Context) {
	components.Textarea(c, &plainValue, components.TextareaProps{Placeholder: "Type your message here."}).Width(320)
}

func AutoGrow(c *ui.Context) {
	ui.Column(c).Gap(8).Width(320).Children(func() {
		components.Label(c, "Auto-growing", components.LabelProps{})
		components.Textarea(c, &autoValue, components.TextareaProps{Placeholder: "Type a few lines and watch it grow...", MinRows: 2})
		ui.Text(c, "The field grows with its content.").FontSize(13)
	})
}

func Fixed(c *ui.Context) {
	ui.Column(c).Gap(8).Width(320).Children(func() {
		components.Label(c, "Fixed height", components.LabelProps{})
		components.Textarea(c, &fixedValue, components.TextareaProps{Placeholder: "This field stays 120 DIPs tall.", Height: 120})
		ui.Text(c, "Height fixes the field; content scrolls past it.").FontSize(13)
	})
}
