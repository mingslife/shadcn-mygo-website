package label

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var email string

func For(c *ui.Context) {
	ui.Column(c).Gap(8).Width(280).Children(func() {
		label := components.Label(c, "Email", components.LabelProps{})
		field := components.Input(c, &email, components.InputProps{Placeholder: "m@example.com"})
		components.LabelFor(label, field)
	})
}
