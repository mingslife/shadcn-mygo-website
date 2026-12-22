package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

func Small() {
	card := components.CardWith(components.CardProps{Small: true}, func() {
		components.CardHeader("Scheduled reports", "Weekly snapshots. No more manual exports.")
		components.CardContent(func() {
			ui.Column().Style(s.Gap(8), s.Padding(8, 0, 8, 0)).Children(func() {
				for _, line := range []string{
					"Choose a schedule (daily, or weekly).",
					"Send to channels or specific teammates.",
					"Include charts, tables, and key metrics.",
				} {
					line := line
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Icon(chevronRight).Style(s.FontSize(16), s.TextColor(theme.TokensOf().MutedForeground))
						ui.Text(line).Style(s.FontSize(14))
					})
				}
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				components.Button("Set up scheduled reports", components.ButtonProps{Size: components.ButtonSizeSM}).Style(s.Width(s.Fill))
				components.Button("See what's new", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).Style(s.Width(s.Fill))
			})
		})).Style(s.Width(s.Fill))
	})
	components.CardWithFooter(card).Style(s.Width(320))
}
