package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var email, password = ui.NewSignal(""), ui.NewSignal("")

// forgotLink is the docs' plain anchor: text-sm foreground, underlined on
// hover, with no button padding or height.
func forgotLink(label string) ui.Element {
	hovered := ui.NewSignal(false)
	e := ui.ButtonBase().Style(s.Padding(0), s.Height(20), s.Cursor(s.CursorPointer), s.Background(s.Transparent)).FocusRing(false)
	e.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.FixedLineHeight(20), s.TextColor(theme.TokensOf().Foreground), s.UnderlineOffset(4), s.Underline(hovered))
	})
	e.OnHover(hovered.Set)
	return e
}

// loginFields is the form shared by the login-card demos.
func loginFields() {
	ui.Column().Style(s.Gap(24)).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			components.Label("Email", components.LabelProps{})
			components.Input(email, components.InputProps{Placeholder: "m@example.com"}).Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				components.Label("Password", components.LabelProps{})
				forgotLink("Forgot your password?")
			})
			components.Input(password, components.InputProps{}).Style(s.Width(s.Fill))
		})
	})
}

// loginCard is the docs' login card with the given props.
func loginCard(p components.CardProps) {
	card := components.CardWith(p, func() {
		components.CardHeaderAction("Login to your account", "Enter your email below to login to your account", func() {
			components.Button("Sign Up", components.ButtonProps{Variant: components.ButtonLink})
		})
		components.CardContent(func() { loginFields() })
		components.CardFooterCorners(components.CardFooter(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				components.Button("Login", components.ButtonProps{}).Style(s.Width(s.Fill))
				components.Button("Login with Google", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Width(s.Fill))
			})
		})).Style(s.Width(s.Fill))
	})
	components.CardWithFooter(card).Style(s.Width(384))
}

func Demo() { loginCard(components.CardProps{}) }
