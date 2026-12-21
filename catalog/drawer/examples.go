package drawer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Use the preview's available width: an embedded canvas is narrower than
// the browser window even on desktop.
const desktopWidth = 540

func responsiveDrawer(c *ui.Context, title string) components.DrawerProps {
	width, _ := c.Size()
	if width >= desktopWidth {
		return components.DrawerProps{Title: title, SwipeDirection: components.DrawerRight, Width: 384}
	}
	return components.DrawerProps{Title: title, ShowSwipeHandle: true}
}

func trigger(c *ui.Context, label string, variant components.ButtonVariant) *bool {
	button := components.Button(c, label, components.ButtonProps{Variant: variant}).Radius(999)
	open := ui.Local(button, "open", func() bool { return false })
	if button.Clicked() {
		*open = true
	}
	return open
}

func closeButton(c *ui.Context, open *bool, label string, variant components.ButtonVariant) {
	if components.Button(c, label, components.ButtonProps{Variant: variant}).Radius(999).Clicked() {
		*open = false
		c.Invalidate()
	}
}

func placeholder(c *ui.Context, height float32) {
	tk := theme.TokensOf(c)
	ui.Column(c).Grow(1).MinHeight(0).Padding(16).Children(func() {
		body := ui.Box(c).Grow(1).FillWidth().Radius(tk.Radius + 8).Background(tk.Muted)
		if height > 0 {
			body.Height(height)
		}
	})
}

func Position(c *ui.Context) {
	open := trigger(c, "Open Left Drawer", components.ButtonSecondary)
	components.Drawer(c, open, components.DrawerProps{
		Title: "Move Goal", SwipeDirection: components.DrawerLeft, Width: sideWidth(c),
	}, func() {
		components.DrawerHeader(c, "Move Goal", "Set your daily activity goal.")
		placeholder(c, 0)
		components.DrawerFooter(c, func() { closeButton(c, open, "Close", components.ButtonDefault) })
	})
}

func SwipeHandle(c *ui.Context) {
	open := trigger(c, "Open Drawer", components.ButtonSecondary)
	components.Drawer(c, open, components.DrawerProps{Title: "Drawer", ShowSwipeHandle: true}, func() {
		components.DrawerHeader(c, "Drawer", "Drawer with a swipe handle.")
		placeholder(c, 320)
		components.DrawerFooter(c, func() { closeButton(c, open, "Close", components.ButtonDefault) })
	})
}

func NonModal(c *ui.Context) {
	open := trigger(c, "Non Modal", components.ButtonOutline)
	components.Drawer(c, open, components.DrawerProps{
		Title: "Non Modal Drawer", SwipeDirection: components.DrawerRight, Width: sideWidth(c),
		NonModal: true, DisablePointerDismissal: true,
	}, func() {
		components.DrawerHeader(c, "Non Modal Drawer", "")
		placeholder(c, 0)
		components.DrawerFooter(c, func() { closeButton(c, open, "Close", components.ButtonDefault) })
	})
}

func sideWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	return min(384, w*.75)
}

func SnapPoints(c *ui.Context) {
	open := trigger(c, "Open Snap Drawer", components.ButtonOutline)
	components.Drawer(c, open, components.DrawerProps{
		Title: "Snap points", ShowSwipeHandle: true, SnapPoints: []float32{496, 1},
	}, func() {
		components.DrawerHeader(c, "Snap points", "Drag the drawer to snap between a compact peek and a near full-height view.")
		placeholder(c, 320)
		components.DrawerFooter(c, func() { closeButton(c, open, "Close", components.ButtonDefault) })
	})
}
