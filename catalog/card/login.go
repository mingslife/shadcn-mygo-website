package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var email, password = ui.NewSignal(""), ui.NewSignal("")

// loginFields is the form shared by the login-card demos.
func loginFields() {
	ui.Column().Style(s.Gap(20)).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			components.Label("Email", components.LabelProps{})
			components.Input(email, components.InputProps{Placeholder: "m@example.com"}).Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				components.Label("Password", components.LabelProps{})
				ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
					// text-sm font-normal, as the docs' plain link (not a size-xs button).
					b := components.Button("Forgot your password?", components.ButtonProps{Variant: components.ButtonLink})
					b.Style(s.FontWeight(400))
				})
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
