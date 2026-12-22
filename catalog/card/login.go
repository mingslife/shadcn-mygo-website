package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var email, password string

// loginFields is the form shared by the login-card demos.
func loginFields(c *ui.Context) {
	ui.Column(c).Gap(20).Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			components.Label(c, "Email", components.LabelProps{})
			components.Input(c, &email, components.InputProps{Placeholder: "m@example.com"}).FillWidth()
		})
		ui.Column(c).Gap(8).Children(func() {
			ui.Row(c).Center().Children(func() {
				components.Label(c, "Password", components.LabelProps{})
				ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
					// text-sm font-normal, as the docs' plain link (not a size-xs button).
					b := components.Button(c, "Forgot your password?", components.ButtonProps{Variant: components.ButtonLink})
					b.FontWeight(400)
				})
			})
			components.Input(c, &password, components.InputProps{}).FillWidth()
		})
	})
}

// loginCard is the docs' login card with the given props.
func loginCard(c *ui.Context, p components.CardProps) {
	card := components.CardWith(c, p, func() {
		components.CardHeaderAction(c, "Login to your account", "Enter your email below to login to your account", func() {
			components.Button(c, "Sign Up", components.ButtonProps{Variant: components.ButtonLink})
		})
		components.CardContent(c, func() { loginFields(c) })
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			ui.Column(c).Gap(8).FillWidth().Children(func() {
				components.Button(c, "Login", components.ButtonProps{}).FillWidth()
				components.Button(c, "Login with Google", components.ButtonProps{Variant: components.ButtonOutline}).FillWidth()
			})
		})).FillWidth()
	})
	components.CardWithFooter(c, card).Width(384)
}

func Demo(c *ui.Context) { loginCard(c, components.CardProps{}) }
