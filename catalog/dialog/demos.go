package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool
var name, username string

func Demo(c *ui.Context) {
	if components.Button(c, "Edit Profile", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		open = true
	}
	components.Dialog(c, &open, components.DialogProps{Title: "Edit profile"}, func() {
		components.DialogHeader(c, "Edit profile", "Make changes to your profile here. Click save when you're done.")
		ui.Column(c).Gap(12).Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				label := components.Label(c, "Name", components.LabelProps{})
				field := components.Input(c, &name, components.InputProps{})
				components.LabelFor(label, field)
			})
			ui.Column(c).Gap(6).Children(func() {
				label := components.Label(c, "Username", components.LabelProps{})
				field := components.Input(c, &username, components.InputProps{})
				components.LabelFor(label, field)
			})
		})
		components.DialogFooter(c, func() {
			if components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				open = false
			}
			if components.Button(c, "Save changes", components.ButtonProps{}).Clicked() {
				open = false
			}
		})
	})
}
