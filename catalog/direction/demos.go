package direction

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/card"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var languages = []card.LoginLocale{card.Locale("en"), card.Locale("ar"), card.Locale("he")}

// Demo starts in Arabic and switches the card's copy and layout together.
func Demo() {
	card.ResetLocalizedLogin()
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.Background))
	selected := ui.NewSignal(languages[1].Label)
	root.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 16, 0, 16), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{
					Options: []string{languages[0].Label, languages[1].Label, languages[2].Label},
					Width:   144,
					Title:   "Language",
				})
			})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				for _, t := range languages {
					if t.Label == selected.Get() {
						card.LocalizedLogin(t)
						break
					}
				}
			})
		})
	})
}
