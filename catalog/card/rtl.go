package card

import (
	_ "embed"
	"encoding/json"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

//go:embed login-locales.json
var loginLocalesJSON []byte

type LoginLocale struct {
	Label, Dir, Title, Description, SignUp, Email, Password, ForgotPassword, Login, LoginWithGoogle string
}

var loginLocales = func() map[string]LoginLocale {
	var locales map[string]LoginLocale
	if err := json.Unmarshal(loginLocalesJSON, &locales); err != nil {
		panic(err)
	}
	return locales
}()

func Locale(language string) LoginLocale { return loginLocales[language] }

func RTL(c *ui.Context) {
	LocalizedLogin(c, Locale("ar"))
}

// LocalizedLogin is the login card shared by the Card and Direction previews.
func LocalizedLogin(c *ui.Context, t LoginLocale) {
	dir := components.DirectionLeftToRight
	if t.Dir == "rtl" {
		dir = components.DirectionRightToLeft
	}
	width, _ := c.Size()
	components.DirectionProvider(c, dir, func() {
		card := components.Card(c, func() {
			components.CardHeaderAction(c, t.Title, t.Description, func() {
				components.Button(c, t.SignUp, components.ButtonProps{Variant: components.ButtonLink})
			})
			components.CardContent(c, func() {
				fields := ui.Column(c).FillWidth().Gap(24)
				type credentials struct{ email, password string }
				s := ui.Local(fields, "credentials", func() credentials { return credentials{} })
				fields.Children(func() {
					ui.Column(c).Gap(8).Children(func() {
						label := components.Label(c, t.Email, components.LabelProps{})
						input := components.Input(c, &s.email, components.InputProps{Placeholder: "m@example.com"}).FillWidth()
						components.LabelFor(label, input)
					})
					ui.Column(c).Gap(8).Children(func() {
						var label ui.Element
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							label = components.Label(c, t.Password, components.LabelProps{})
							components.Button(c, t.ForgotPassword, components.ButtonProps{Variant: components.ButtonLink}).
								FontWeight(400).PaddingX(0)
						})
						input := components.Input(c, &s.password, components.InputProps{}).Password().FillWidth()
						components.LabelFor(label, input)
					})
				})
			})
			components.CardFooterCorners(c, components.CardFooter(c, func() {
				ui.Column(c).Gap(8).FillWidth().Children(func() {
					components.Button(c, t.Login, components.ButtonProps{}).FillWidth()
					components.Button(c, t.LoginWithGoogle, components.ButtonProps{Variant: components.ButtonOutline}).FillWidth()
				})
			})).FillWidth()
		})
		components.CardWithFooter(c, card).Width(min(384, max(0, width-40)))
	})
}
