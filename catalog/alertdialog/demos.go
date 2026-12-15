package alertdialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool

func Demo(c *ui.Context) {
	if components.Button(c, "Show Dialog", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		open = true
	}
	components.AlertDialog(c, &open,
		"Are you absolutely sure?",
		"This action cannot be undone. This will permanently delete your account and remove your data from our servers.",
		func() {
			if components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				open = false
			}
			if components.Button(c, "Continue", components.ButtonProps{Variant: components.ButtonDestructive}).Clicked() {
				open = false
			}
		})
}
