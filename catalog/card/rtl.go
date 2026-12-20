package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var rtlEmail, rtlPassword string

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		card := components.Card(c, func() {
			components.CardHeaderAction(c, "تسجيل الدخول إلى حسابك",
				"أدخل بريدك الإلكتروني أدناه لتسجيل الدخول إلى حسابك", func() {
					components.Button(c, "إنشاء حساب", components.ButtonProps{Variant: components.ButtonLink})
				})
			components.CardContent(c, func() {
				ui.Column(c).Gap(20).Children(func() {
					ui.Column(c).Gap(8).Children(func() {
						components.Label(c, "البريد الإلكتروني", components.LabelProps{})
						components.Input(c, &rtlEmail, components.InputProps{Placeholder: "m@example.com"}).FillWidth()
					})
					ui.Column(c).Gap(8).Children(func() {
						ui.Row(c).Center().Children(func() {
							components.Label(c, "كلمة المرور", components.LabelProps{})
							ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
								b := components.Button(c, "نسيت كلمة المرور؟", components.ButtonProps{Variant: components.ButtonLink})
								b.FontWeight(400)
							})
						})
						components.Input(c, &rtlPassword, components.InputProps{}).FillWidth()
					})
				})
			})
			components.CardFooterCorners(c, components.CardFooter(c, func() {
				ui.Column(c).Gap(8).FillWidth().Children(func() {
					components.Button(c, "تسجيل الدخول", components.ButtonProps{}).FillWidth()
					components.Button(c, "تسجيل الدخول باستخدام Google", components.ButtonProps{Variant: components.ButtonOutline}).FillWidth()
				})
			})).FillWidth()
		})
		components.CardWithFooter(c, card).Width(384)
	})
}
