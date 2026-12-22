package badge

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	badgeCheck   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z"/><path d="m9 12 2 2 4-4"/></svg>`))
	bookmark     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z"/></svg>`))
	arrowUpRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 7h10v10"/><path d="M7 17 17 7"/></svg>`))
)

// Demo is the docs hero: the four core variants, centered.
func Demo() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.Badge("Badge", components.BadgeProps{})
		components.Badge("Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
		components.Badge("Destructive", components.BadgeProps{Variant: components.BadgeDestructive})
		components.Badge("Outline", components.BadgeProps{Variant: components.BadgeOutline})
	})
}

func Variants() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		components.Badge("Default", components.BadgeProps{})
		components.Badge("Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
		components.Badge("Destructive", components.BadgeProps{Variant: components.BadgeDestructive})
		components.Badge("Outline", components.BadgeProps{Variant: components.BadgeOutline})
		components.Badge("Ghost", components.BadgeProps{Variant: components.BadgeGhost})
	})
}

func Icon() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		components.Badge("Verified", components.BadgeProps{Variant: components.BadgeSecondary, Icon: badgeCheck})
		components.Badge("Bookmark", components.BadgeProps{Variant: components.BadgeOutline, Icon: bookmark, IconEnd: true})
	})
}

func Spinner() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		components.Badge("Deleting", components.BadgeProps{Variant: components.BadgeDestructive, Spinner: true})
		components.Badge("Generating", components.BadgeProps{Variant: components.BadgeSecondary, Spinner: true, SpinnerEnd: true})
	})
}

func Link() {
	components.Badge("Open Link", components.BadgeProps{Icon: arrowUpRight, IconEnd: true, Href: "#link"})
}

// colorPair is a custom surface: light bg-50/text-700, dark bg-950/text-300.
type colorPair struct {
	label            string
	lightBg, lightFg s.Color
	darkBg, darkFg   s.Color
}

var colors = []colorPair{
	{"Blue", s.RGB(239, 246, 255), s.RGB(29, 78, 216), s.RGB(23, 37, 84), s.RGB(147, 197, 253)},
	{"Green", s.RGB(240, 253, 244), s.RGB(21, 128, 61), s.RGB(5, 46, 22), s.RGB(134, 239, 172)},
	{"Sky", s.RGB(240, 249, 255), s.RGB(3, 105, 161), s.RGB(8, 47, 73), s.RGB(125, 211, 252)},
	{"Purple", s.RGB(250, 245, 255), s.RGB(126, 34, 206), s.RGB(59, 7, 100), s.RGB(216, 180, 254)},
	{"Red", s.RGB(254, 242, 242), s.RGB(185, 28, 28), s.RGB(69, 10, 10), s.RGB(252, 165, 165)},
}

func Colors() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, cp := range colors {
			bg, fg := cp.lightBg, cp.lightFg
			if tk.Dark {
				bg, fg = cp.darkBg, cp.darkFg
			}
			components.Badge(cp.label, components.BadgeProps{Color: bg, TextColor: fg})
		}
	})
}

// RTL lays the hero row plus the icon badges right to left, in Arabic.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			components.Badge("شارة", components.BadgeProps{})
			components.Badge("ثانوي", components.BadgeProps{Variant: components.BadgeSecondary})
			components.Badge("مدمر", components.BadgeProps{Variant: components.BadgeDestructive})
			components.Badge("مخطط", components.BadgeProps{Variant: components.BadgeOutline})
			components.Badge("متحقق", components.BadgeProps{Variant: components.BadgeSecondary, Icon: badgeCheck})
			components.Badge("إشارة مرجعية", components.BadgeProps{Variant: components.BadgeOutline, Icon: bookmark, IconEnd: true})
		})
	})
}
