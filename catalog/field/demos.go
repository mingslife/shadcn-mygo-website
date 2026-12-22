package field

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var name string

func Invalid(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Field(c, components.FieldProps{
			Label:    "Username",
			Error:    "This username is already taken.",
			Required: true,
		}, func() ui.Element {
			return components.Input(c, &name, components.InputProps{Placeholder: "shadcn", Invalid: true})
		}).Width(previewWidth(c, 320))
	})
}
