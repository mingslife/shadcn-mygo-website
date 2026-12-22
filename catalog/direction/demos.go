package direction

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/card"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var languages = []card.LoginLocale{card.Locale("en"), card.Locale("ar"), card.Locale("he")}

// Demo starts in Arabic and switches the card's copy and layout together.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	root := ui.Column(c).Fill().Background(tk.Background)
	selected := ui.Local(root, "language", func() string { return languages[1].Label })
	root.Children(func() {
		ui.Row(c).Direction(ui.LeftToRight).FillWidth().Height(64).Shrink(0).
			AlignItems(ui.Center).PaddingX(16).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{
					Options: []string{languages[0].Label, languages[1].Label, languages[2].Label},
					Width:   144,
					Title:   "Language",
				})
			})
		ui.Column(c).FillWidth().Grow(1).Center().Children(func() {
			for _, t := range languages {
				if t.Label == *selected {
					card.LocalizedLogin(c, t)
					break
				}
			}
		})
	})
}
