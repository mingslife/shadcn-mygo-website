package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var termsScroll = ui.NewScrollState()

var terms = []string{
	"These terms govern your use of the workspace, including access to shared documents, project files, and collaboration tools.",
	"You are responsible for the content you upload and for ensuring that your team has the appropriate permissions to view or edit it.",
	"We may update features or limits as the service evolves. When those changes materially affect your workflow, we will notify your workspace administrators.",
	"By continuing, you agree to keep your account credentials secure and to follow your organization's acceptable use policies.",
}

// EdgeToEdge runs the terms block to the card's edges, as
// -mx-(--card-spacing) with -mb on the Content above a footer.
func EdgeToEdge() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardHeader("Terms of Service", "Review the terms before accepting the agreement.")
		// -mb-(--card-spacing): the block touches the footer, no section gap.
		components.CardContentEdge(func() {
			ui.ScrollView().TrackScroll(termsScroll).Style(s.Height(192), s.Width(s.Fill), s.Margin(0, 0, -16, 0), s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))), s.BorderColor(tk.Border), s.BorderWidth(1, 0, 0, 0)).
				Children(func() {
					ui.Column().Style(s.Gap(16), s.Padding(16), s.Width(s.Fill)).Children(func() {
						for _, p := range terms {
							ui.Text(p).Style(s.FontSize(14), s.LineHeight(1.625))
						}
					})
				})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			ui.Row().Style(s.Gap(8), s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				components.Button("Decline", components.ButtonProps{Variant: components.ButtonOutline})
				components.Button("Accept", components.ButtonProps{})
			})
		})).Style(s.Width(s.Fill))
	})
	components.CardWithFooter(card).Style(s.Width(384))
}
