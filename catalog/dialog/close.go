package dialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func CloseButton() {
	trigger := components.Button("Share", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	components.Dialog(open, components.DialogProps{Title: "Share link", Width: 448}, func() {
		components.DialogHeader("Share link", "Anyone who has this link will be able to view this.")
		link := ui.NewSignal("https://ui.shadcn.com/docs/installation")
		components.Input(link, components.InputProps{ReadOnly: true}).Label("Link")
		components.DialogFooter(func() {
			components.Button("Close", components.ButtonProps{}).OnClick(func() {
				open.Set(false)
			})
		}).Style(s.Justify(s.Start))
	})
}

func NoCloseButton() {
	trigger := components.Button("No Close Button", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	components.Dialog(open, components.DialogProps{Title: "No Close Button", HideClose: true}, func() {
		components.DialogHeader("No Close Button", "This dialog doesn't have a close button in the top-right corner.")
	})
}
