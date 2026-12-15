package field

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var payment, name, message string

func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.FieldSet(c, "Payment Details", func() {
			components.Field(c, components.FieldProps{
				Label:       "Payment Method",
				Description: "All transactions are secure and encrypted.",
			}, func() ui.Element {
				return components.Input(c, &payment, components.InputProps{Placeholder: "Visa ending in 1234"})
			}).Width(360)
			ui.Column(c).Gap(16).Width(360).Children(func() {
				components.Field(c, components.FieldProps{Label: "Name on Card", Required: true}, func() ui.Element {
					return components.Input(c, &name, components.InputProps{Placeholder: "Evil Rabbit"})
				})
				components.Field(c, components.FieldProps{Label: "Message", Description: "This will be sent with the receipt."}, func() ui.Element {
					return components.Textarea(c, &message, components.TextareaProps{Placeholder: "Type your message..."})
				})
			})
			components.Button(c, "Save", components.ButtonProps{}).Width(360)
		}).Width(360)
	})
}

func Invalid(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Field(c, components.FieldProps{
			Label:    "Username",
			Error:    "This username is already taken.",
			Required: true,
		}, func() ui.Element {
			return components.Input(c, &name, components.InputProps{Placeholder: "shadcn", Invalid: true})
		}).Width(320)
	})
}
