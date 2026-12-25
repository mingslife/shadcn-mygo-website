package drawer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Use the preview's available width: an embedded canvas is narrower than
// the browser window even on desktop.
const desktopWidth = 540

func responsiveDrawer(title string) components.DrawerProps {
	width := ui.Current().Size().Get().Width
	if width >= desktopWidth {
		return components.DrawerProps{Title: title, SwipeDirection: components.DrawerRight, Width: 384}
	}
	return components.DrawerProps{Title: title, ShowSwipeHandle: true}
}

// rheaButtonStyle gives e the Drawer page's base-rhea button look: rounded-2xl
// (radius+8 = 18) and px-3 (12), as the docs' buttons in this style.
func rheaButtonStyle(e ui.Element) ui.Element {
	tk := theme.TokensOf()
	return e.Style(s.Radius(tk.Radius+8), s.PaddingStart(12), s.PaddingEnd(12))
}

func triggerButton(label string, variant components.ButtonVariant) *ui.Signal[bool] {
	open := ui.NewSignal(false)
	rheaButtonStyle(components.Button(label, components.ButtonProps{Variant: variant})).OnClick(func() {
		open.Set(true)
	})
	return open
}

func closeButton(open *ui.Signal[bool], label string, variant components.ButtonVariant) {
	rheaButtonStyle(components.Button(label, components.ButtonProps{Variant: variant})).OnClick(func() {
		open.Set(false)
	})
}

// placeholder draws the docs' body tile: rounded-2xl bg-muted, either filling
// the body (size-full, height 0) or a fixed h-80 / h-* height.
func placeholder(height float32) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(16)).Children(func() {
		body := ui.Box().Style(s.Width(s.Fill), s.Radius(tk.Radius+8), s.Background(tk.Muted))
		if height > 0 {
			body.Style(s.Height(height))
		} else {
			body.Style(s.Grow(1))
		}
	})
}

func Position() {
	open := triggerButton("Open Left Drawer", components.ButtonSecondary)
	components.Drawer(open, components.DrawerProps{
		Title: "Move Goal", SwipeDirection: components.DrawerLeft, Width: sideWidth(),
	}, func() {
		components.DrawerHeader("Move Goal", "Set your daily activity goal.")
		placeholder(0)
		components.DrawerFooter(func() { closeButton(open, "Close", components.ButtonDefault) })
	})
}

func SwipeHandle() {
	open := triggerButton("Open Drawer", components.ButtonSecondary)
	components.Drawer(open, components.DrawerProps{Title: "Drawer", ShowSwipeHandle: true}, func() {
		components.DrawerHeader("Drawer", "Drawer with a swipe handle.")
		placeholder(320)
		components.DrawerFooter(func() { closeButton(open, "Close", components.ButtonDefault) })
	})
}

func NonModal() {
	open := triggerButton("Non Modal", components.ButtonOutline)
	components.Drawer(open, components.DrawerProps{
		Title: "Non Modal Drawer", SwipeDirection: components.DrawerRight, Width: sideWidth(),
		NonModal: true, DisablePointerDismissal: true,
	}, func() {
		components.DrawerHeader("Non Modal Drawer", "")
		placeholder(0)
		components.DrawerFooter(func() { closeButton(open, "Close", components.ButtonDefault) })
	})
}

func sideWidth() float32 {
	w := ui.Current().Size().Get().Width
	return min(384, w*.75)
}

func SnapPoints() {
	open := triggerButton("Open Snap Drawer", components.ButtonOutline)
	components.Drawer(open, components.DrawerProps{
		Title: "Snap points", ShowSwipeHandle: true, SnapPoints: []float32{496, 1},
	}, func() {
		components.DrawerHeader("Snap points", "Drag the drawer to snap between a compact peek and a near full-height view.")
		placeholder(320)
		components.DrawerFooter(func() { closeButton(open, "Close", components.ButtonDefault) })
	})
}
