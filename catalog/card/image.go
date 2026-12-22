package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Image puts a full-bleed cover above the header, as an <img> first child:
// the card's top padding goes, the Clip rounds the image's corners.
func Image() {
	tk := theme.TokensOf()
	cover := s.Hex("#3F3F3F")
	if tk.Dark {
		cover = s.Hex("#262626")
	}
	card := components.Card(func() {
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9.0), s.Background(cover))
		components.CardHeaderAction("Design systems meetup",
			"A practical talk on component APIs, accessibility, and shipping faster.", func() {
				components.Badge("Featured", components.BadgeProps{Variant: components.BadgeSecondary})
			})
		components.CardFooterCorners(components.CardFooter(func() {
			components.Button("View Event", components.ButtonProps{}).Style(s.Width(s.Fill))
		})).Style(s.Width(s.Fill))
	})
	components.CardWithFooter(card).Style(s.Padding(0, 0, 0, 0)).Style(s.Width(384))
}
