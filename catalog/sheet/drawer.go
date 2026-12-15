package sheet

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool

// Drawer is Sheet's bottom edge, as shadcn's Drawer (vaul).
func DrawerDemo(c *ui.Context) {
	if components.Button(c, "Open Drawer", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		open = true
	}
	components.Sheet(c, &open, components.SheetProps{Side: components.SheetBottom, Size: 220, Title: "Move Goal"}, func() {
		components.H4(c, "Move Goal")
		components.Muted(c, "Set your daily activity goal.")
		if components.Button(c, "Close", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
			open = false
		}
	})
}
