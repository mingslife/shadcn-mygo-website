package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	bookmark, rtlBookmark      = ui.NewSignal(false), ui.NewSignal(false)
	outlineItalic, outlineBold = ui.NewSignal(false), ui.NewSignal(false)
	textItalic                 = ui.NewSignal(false)
	small, def, large          = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
)

var (
	bookmarkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"/></svg>`))
	// The pressed bookmark fills in, as group-aria-pressed:fill-foreground.
	bookmarkFilled = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"/></svg>`))
	boldIcon       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/></svg>`))
	italicIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/></svg>`))
)

// Demo is the docs hero: a small outline bookmark whose icon fills in
// when pressed.
func Demo() {
	components.Toggle(bookmark, "Bookmark", components.ToggleProps{
		Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
		Icon: bookmarkIcon, IconOn: bookmarkFilled, Title: "Toggle bookmark",
	})
}

// Outline shows the bordered variant with icon and text.
func Outline() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Toggle(outlineItalic, "Italic", components.ToggleProps{
			Variant: components.ToggleOutline, Icon: italicIcon, Title: "Toggle italic",
		})
		components.Toggle(outlineBold, "Bold", components.ToggleProps{
			Variant: components.ToggleOutline, Icon: boldIcon, Title: "Toggle bold",
		})
	})
}

// Text is the default transparent variant with an icon and text.
func Text() {
	components.Toggle(textItalic, "Italic", components.ToggleProps{
		Icon: italicIcon, Title: "Toggle italic",
	})
}

// Sizes shows the three sizes of the outline variant.
func Sizes() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Toggle(small, "Small", components.ToggleProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM, Title: "Toggle small",
		})
		components.Toggle(def, "Default", components.ToggleProps{
			Variant: components.ToggleOutline, Title: "Toggle default",
		})
		components.Toggle(large, "Large", components.ToggleProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeLG, Title: "Toggle large",
		})
	})
}

// Disabled fades both variants and stops them responding.
func Disabled() {
	on, off := ui.NewSignal(false), ui.NewSignal(false)
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Toggle(on, "Disabled", components.ToggleProps{
			Disabled: true, Title: "Toggle disabled",
		})
		components.Toggle(off, "Disabled", components.ToggleProps{
			Variant: components.ToggleOutline, Disabled: true, Title: "Toggle disabled outline",
		})
	})
}

// RTL lays the bookmark toggle right to left with an Arabic label.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.Toggle(rtlBookmark, "إشارة مرجعية", components.ToggleProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
			Icon: bookmarkIcon, IconOn: bookmarkFilled, Title: "Toggle bookmark",
		})
	})
}
