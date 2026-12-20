package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var termsScroll ui.ScrollState

var terms = []string{
	"These terms govern your use of the workspace, including access to shared documents, project files, and collaboration tools.",
	"You are responsible for the content you upload and for ensuring that your team has the appropriate permissions to view or edit it.",
	"We may update features or limits as the service evolves. When those changes materially affect your workflow, we will notify your workspace administrators.",
	"By continuing, you agree to keep your account credentials secure and to follow your organization's acceptable use policies.",
}

// EdgeToEdge runs the terms block to the card's edges, as
// -mx-(--card-spacing) with -mb on the Content above a footer.
func EdgeToEdge(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardHeader(c, "Terms of Service", "Review the terms before accepting the agreement.")
		// -mb-(--card-spacing): the block touches the footer, no section gap.
		components.CardContentEdge(c, func() {
			ui.Scroll(c).TrackScroll(&termsScroll).Height(192).FillWidth().MarginBottom(-16).
				Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))).
				BorderWidth(1, 0, 0, 0).BorderColor(tk.Border).
				Children(func() {
					ui.Column(c).Gap(16).Padding(16).FillWidth().Children(func() {
						for _, p := range terms {
							ui.Text(c, p).FontSize(14).LineHeight(1.6)
						}
					})
				})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			ui.Row(c).Gap(8).FillWidth().Justify(ui.End).Children(func() {
				components.Button(c, "Decline", components.ButtonProps{Variant: components.ButtonOutline})
				components.Button(c, "Accept", components.ButtonProps{})
			})
		})).FillWidth()
	})
	components.CardWithFooter(c, card).Width(384)
}
