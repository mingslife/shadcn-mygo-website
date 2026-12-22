package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

func Small(c *ui.Context) {
	card := components.CardWith(c, components.CardProps{Small: true}, func() {
		components.CardHeader(c, "Scheduled reports", "Weekly snapshots. No more manual exports.")
		components.CardContent(c, func() {
			ui.Column(c).Gap(8).PaddingY(8).Children(func() {
				for _, line := range []string{
					"Choose a schedule (daily, or weekly).",
					"Send to channels or specific teammates.",
					"Include charts, tables, and key metrics.",
				} {
					line := line
					ui.Row(c).Gap(8).Children(func() {
						ui.Icon(c, chevronRight).FontSize(16).TextColor(theme.TokensOf(c).MutedForeground)
						ui.Text(c, line).FontSize(14)
					})
				}
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			ui.Column(c).Gap(8).FillWidth().Children(func() {
				components.Button(c, "Set up scheduled reports", components.ButtonProps{Size: components.ButtonSizeSM}).FillWidth()
				components.Button(c, "See what's new", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).FillWidth()
			})
		})).FillWidth()
	})
	components.CardWithFooter(c, card).Width(320)
}
