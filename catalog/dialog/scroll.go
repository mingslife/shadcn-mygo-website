package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func StickyFooter(c *ui.Context) {
	scrollDialog(c, "Sticky Footer", "This dialog has a sticky footer that stays visible while the content scrolls.", true)
}

func ScrollableContent(c *ui.Context) {
	scrollDialog(c, "Scrollable Content", "This is a dialog with scrollable content.", false)
}

func scrollDialog(c *ui.Context, title, description string, footer bool) {
	trigger := components.Button(c, title, components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	components.Dialog(c, open, components.DialogProps{Title: title}, func() {
		components.DialogHeader(c, title, description)
		_, height := c.Size()
		ui.Scroll(c).FillWidth().Height(height / 2).Scrollbars(false).Gap(16).Children(func() {
			for range 10 {
				ui.Text(c, paragraph).FontSize(14).LineHeight(1.5).Shrink(0)
			}
		})
		if footer {
			components.DialogFooter(c, func() {
				if components.Button(c, "Close", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
					*open = false
				}
			})
		}
	})
}

const paragraph = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."
