package field

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var name = ui.NewSignal("")

func Invalid() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Field(components.FieldProps{
			Label:    "Username",
			Error:    "This username is already taken.",
			Required: true,
		}, func() ui.Element {
			return components.Input(name, components.InputProps{Placeholder: "shadcn", Invalid: true})
		}).Style(s.Width(previewWidth(320)))
	})
}
