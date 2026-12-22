package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Image puts a full-bleed cover above the header, as an <img> first child:
// the card's top padding goes, the Clip rounds the image's corners.
func Image(c *ui.Context) {
	tk := theme.TokensOf(c)
	cover := ui.Hex("#3F3F3F")
	if tk.Dark {
		cover = ui.Hex("#262626")
	}
	card := components.Card(c, func() {
		ui.Box(c).FillWidth().AspectRatio(16.0 / 9.0).Background(cover)
		components.CardHeaderAction(c, "Design systems meetup",
			"A practical talk on component APIs, accessibility, and shipping faster.", func() {
				components.Badge(c, "Featured", components.BadgeProps{Variant: components.BadgeSecondary})
			})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			components.Button(c, "View Event", components.ButtonProps{}).FillWidth()
		})).FillWidth()
	})
	components.CardWithFooter(c, card).Padding(0, 0, 0, 0).Width(384)
}
