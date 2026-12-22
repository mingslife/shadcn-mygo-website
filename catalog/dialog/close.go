package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func CloseButton(c *ui.Context) {
	trigger := components.Button(c, "Share", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	components.Dialog(c, open, components.DialogProps{Title: "Share link", Width: 448}, func() {
		components.DialogHeader(c, "Share link", "Anyone who has this link will be able to view this.")
		link := "https://ui.shadcn.com/docs/installation"
		components.Input(c, &link, components.InputProps{}).ReadOnly(true).Label("Link")
		components.DialogFooter(c, func() {
			if components.Button(c, "Close", components.ButtonProps{}).Clicked() {
				*open = false
			}
		}).Justify(ui.Start)
	})
}

func NoCloseButton(c *ui.Context) {
	trigger := components.Button(c, "No Close Button", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	components.Dialog(c, open, components.DialogProps{Title: "No Close Button", HideClose: true}, func() {
		components.DialogHeader(c, "No Close Button", "This dialog doesn't have a close button in the top-right corner.")
	})
}
