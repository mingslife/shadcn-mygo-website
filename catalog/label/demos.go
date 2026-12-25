package label

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var accept = ui.NewSignal(false)
var rtlAccept = ui.NewSignal(false)
var rtlLanguage = ui.NewSignal("Arabic (العربية)")

// Demo is the docs' pair: a checkbox with its label bound by htmlFor.
func Demo() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		box := components.Checkbox(accept, components.CheckboxProps{})
		lbl := components.Label("Accept terms and conditions", components.LabelProps{})
		components.LabelFor(lbl, box)
	})
}

func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(rtlLanguage, components.SelectProps{
				Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
				Width:   144, Title: "Language",
			})
		})
		ui.Dynamic(func() {
			text, dir := "قبول الشروط والأحكام", components.DirectionRightToLeft
			switch rtlLanguage.Get() {
			case "English":
				text, dir = "Accept terms and conditions", components.DirectionLeftToRight
			case "Hebrew (עברית)":
				text = "קבל תנאים והגבלות"
			}
			components.DirectionProvider(dir, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					box := components.Checkbox(rtlAccept, components.CheckboxProps{})
					lbl := components.Label(text, components.LabelProps{})
					components.LabelFor(lbl, box)
				})
			}).Style(s.Width(s.Fill), s.Grow(1))
		})
	})
}
