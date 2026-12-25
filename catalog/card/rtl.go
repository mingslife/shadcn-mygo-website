package card

import (
	_ "embed"
	"encoding/json"

	"github.com/egoist/mygo/style"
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

func Locale(language string) LoginLocale {
	if language == "ar" {
		return arabicLogin
	}
	return loginLocales[language]
}

var arabicLogin = LoginLocale{
	Label: "Arabic (العربية)", Dir: "rtl",
	Title:       "تسجيل الدخول إلى حسابك",
	Description: "أدخل بريدك الإلكتروني أدناه لتسجيل الدخول إلى حسابك",
	SignUp:      "إنشاء حساب", Email: "البريد الإلكتروني", Password: "كلمة المرور",
	ForgotPassword: "نسيت كلمة المرور؟", Login: "تسجيل الدخول",
	LoginWithGoogle: "تسجيل الدخول باستخدام Google",
}

func RTL() {
	LocalizedLogin(arabicLogin)
}

// rtlEmail and rtlPassword keep the login card state across language switches.
var rtlEmail, rtlPassword = ui.NewSignal(""), ui.NewSignal("")

// LocalizedLogin is the login card shared by the Card and Direction previews.
func LocalizedLogin(t LoginLocale) {
	c := ui.Current()
	dir := components.DirectionLeftToRight
	if t.Dir == "rtl" {
		dir = components.DirectionRightToLeft
	}
	width := c.Size().Get().Width
	components.DirectionProvider(dir, func() {
		card := components.Card(func() {
			components.CardHeaderAction(t.Title, t.Description, func() {
				components.Button(t.SignUp, components.ButtonProps{Variant: components.ButtonLink})
			})
			components.CardContent(func() {
				fields := ui.Column().Style(style.Width(style.Fill), style.Gap(24))
				email, password := rtlEmail, rtlPassword
				fields.Children(func() {
					ui.Column().Style(style.Gap(8)).Children(func() {
						label := components.Label(t.Email, components.LabelProps{})
						input := components.Input(email, components.InputProps{Placeholder: "m@example.com"}).Style(style.Width(style.Fill))
						components.LabelFor(label, input)
					})
					ui.Column().Style(style.Gap(8)).Children(func() {
						var label ui.Element
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
							label = components.Label(t.Password, components.LabelProps{})
							forgotLink(t.ForgotPassword)
						})
						input := components.Input(password, components.InputProps{Password: true}).Style(style.Width(style.Fill))
						components.LabelFor(label, input)
					})
				})
			})
			components.CardFooterCorners(components.CardFooter(func() {
				ui.Column().Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
					components.Button(t.Login, components.ButtonProps{}).Style(style.Width(style.Fill))
					components.Button(t.LoginWithGoogle, components.ButtonProps{Variant: components.ButtonOutline}).Style(style.Width(style.Fill))
				})
			})).Style(style.Width(style.Fill))
		})
		components.CardWithFooter(card).Style(style.Width(min(384, max(0, width-40))))
	})
}

// ResetLocalizedLogin clears the login card's fields for a fresh view.
func ResetLocalizedLogin() {
	rtlEmail.Set("")
	rtlPassword.Set("")
}
