package badge

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	badgeCheck = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z"/><path d="m9 12 2 2 4-4"/></svg>`))
	bookmark   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z"/></svg>`))
	arrowUpRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 7h10v10"/><path d="M7 17 17 7"/></svg>`))
)

// Demo is the docs hero: the four core variants, centered.
func Demo(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		components.Badge(c, "Badge", components.BadgeProps{})
		components.Badge(c, "Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
		components.Badge(c, "Destructive", components.BadgeProps{Variant: components.BadgeDestructive})
		components.Badge(c, "Outline", components.BadgeProps{Variant: components.BadgeOutline})
	})
}

func Variants(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Badge(c, "Default", components.BadgeProps{})
		components.Badge(c, "Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
		components.Badge(c, "Destructive", components.BadgeProps{Variant: components.BadgeDestructive})
		components.Badge(c, "Outline", components.BadgeProps{Variant: components.BadgeOutline})
		components.Badge(c, "Ghost", components.BadgeProps{Variant: components.BadgeGhost})
	})
}

func Icon(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Badge(c, "Verified", components.BadgeProps{Variant: components.BadgeSecondary, Icon: badgeCheck})
		components.Badge(c, "Bookmark", components.BadgeProps{Variant: components.BadgeOutline, Icon: bookmark, IconEnd: true})
	})
}

func Spinner(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Badge(c, "Deleting", components.BadgeProps{Variant: components.BadgeDestructive, Spinner: true})
		components.Badge(c, "Generating", components.BadgeProps{Variant: components.BadgeSecondary, Spinner: true, SpinnerEnd: true})
	})
}

func Link(c *ui.Context) {
	components.Badge(c, "Open Link", components.BadgeProps{Icon: arrowUpRight, IconEnd: true, Href: "#link"})
}

// colorPair is a custom surface: light bg-50/text-700, dark bg-950/text-300.
type colorPair struct {
	label                    string
	lightBg, lightFg         ui.Color
	darkBg, darkFg           ui.Color
}

var colors = []colorPair{
	{"Blue", ui.RGB(239, 246, 255), ui.RGB(29, 78, 216), ui.RGB(23, 37, 84), ui.RGB(147, 197, 253)},
	{"Green", ui.RGB(240, 253, 244), ui.RGB(21, 128, 61), ui.RGB(5, 46, 22), ui.RGB(134, 239, 172)},
	{"Sky", ui.RGB(240, 249, 255), ui.RGB(3, 105, 161), ui.RGB(8, 47, 73), ui.RGB(125, 211, 252)},
	{"Purple", ui.RGB(250, 245, 255), ui.RGB(126, 34, 206), ui.RGB(59, 7, 100), ui.RGB(216, 180, 254)},
	{"Red", ui.RGB(254, 242, 242), ui.RGB(185, 28, 28), ui.RGB(69, 10, 10), ui.RGB(252, 165, 165)},
}

func Colors(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Gap(8).Children(func() {
		for _, cp := range colors {
			bg, fg := cp.lightBg, cp.lightFg
			if tk.Dark {
				bg, fg = cp.darkBg, cp.darkFg
			}
			components.Badge(c, cp.label, components.BadgeProps{Color: bg, TextColor: fg})
		}
	})
}

// RTL lays the hero row plus the icon badges right to left, in Arabic.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		ui.Row(c).Gap(8).Center().Children(func() {
			components.Badge(c, "شارة", components.BadgeProps{})
			components.Badge(c, "ثانوي", components.BadgeProps{Variant: components.BadgeSecondary})
			components.Badge(c, "مدمر", components.BadgeProps{Variant: components.BadgeDestructive})
			components.Badge(c, "مخطط", components.BadgeProps{Variant: components.BadgeOutline})
			components.Badge(c, "متحقق", components.BadgeProps{Variant: components.BadgeSecondary, Icon: badgeCheck})
			components.Badge(c, "إشارة مرجعية", components.BadgeProps{Variant: components.BadgeOutline, Icon: bookmark, IconEnd: true})
		})
	})
}