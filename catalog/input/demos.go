package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var demoValue, disabledValue, invalidValue, email string

func Demo(c *ui.Context) {
	ui.Column(c).Gap(8).Width(280).Children(func() {
		label := components.Label(c, "Email", components.LabelProps{})
		field := components.Input(c, &demoValue, components.InputProps{Placeholder: "Email"})
		components.LabelFor(label, field)
	})
}

func Disabled(c *ui.Context) {
	components.Input(c, &disabledValue, components.InputProps{Placeholder: "Email", Disabled: true}).Width(280)
}

func Invalid(c *ui.Context) {
	ui.Column(c).Gap(8).Width(280).Children(func() {
		components.Label(c, "Email", components.LabelProps{})
		components.Input(c, &invalidValue, components.InputProps{Placeholder: "Email", Invalid: true})
		ui.Text(c, "Please enter a valid email.").FontSize(13)
	})
}

func File(c *ui.Context) {
	// MyGo has no file input yet; show the labeled layout placeholder.
	ui.Column(c).Gap(8).Width(280).Children(func() {
		components.Label(c, "Picture", components.LabelProps{})
		components.Input(c, &email, components.InputProps{Placeholder: "No file chosen"})
	})
}
