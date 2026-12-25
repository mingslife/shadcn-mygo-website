package dialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func StickyFooter() {
	scrollDialog("Sticky Footer", "This dialog has a sticky footer that stays visible while the content scrolls.", func(open *ui.Signal[bool]) {
		components.DialogFooter(func() {
			components.Button("Close", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

func ScrollableContent() {
	scrollDialog("Scrollable Content", "This is a dialog with scrollable content.", nil)
}

func scrollDialog(title, description string, footer func(*ui.Signal[bool])) {
	trigger := components.Button(title, components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	components.Dialog(open, components.DialogProps{Title: title}, func() {
		components.DialogHeader(title, description)
		height := ui.Current().Size().Get().Height
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(height/2), s.Gap(16)).Scrollbars(false).Children(func() {
			for range 10 {
				ui.Text(paragraph).Style(s.FontSize(14), s.LineHeight(1.5), s.NoShrink(true))
			}
		})
		if footer != nil {
			footer(open)
		}
	})
}

const paragraph = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."
