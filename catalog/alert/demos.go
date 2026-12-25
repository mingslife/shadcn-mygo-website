package alert

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var checkCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))

var alertCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

var info = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))

var triangle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 20h16a2 2 0 0 0 1.73-2"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>`))

// Demo shows the two stacked callouts of the docs hero.
func Demo() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		components.Alert("Payment successful",
			"Your payment of $29.99 has been processed. A receipt has been sent to your email address.",
			components.AlertProps{Icon: checkCircle}).Style(s.Width(448))
		components.Alert("New feature available",
			"We've added dark mode support. You can enable it in your account settings.",
			components.AlertProps{Icon: info}).Style(s.Width(448))
	})
}

func Basic() {
	components.Alert("Account updated successfully",
		"Your profile information has been saved. Changes will be reflected immediately.",
		components.AlertProps{Icon: checkCircle}).Style(s.Width(448))
}

func Destructive() {
	components.Alert("Payment failed",
		"Your payment could not be processed. Please check your payment method and try again.",
		components.AlertProps{Variant: components.AlertDestructive, Icon: alertCircle}).Style(s.Width(448))
}

func Action() {
	components.Alert("Dark mode is now available",
		"Enable it under your profile settings to get started.",
		components.AlertProps{Action: func() {
			components.Button("Enable", components.ButtonProps{Size: components.ButtonSizeXS})
		}}).Style(s.Width(448))
}

// Colors restyles the returned element with amber colors, as the docs'
// bg-amber-50 dark:bg-amber-950 override: a tinted surface of its own.
func Colors() {
	pure := func(light, dark string) s.Color {
		return theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return s.Hex(dark)
			}
			return s.Hex(light)
		})
	}
	bg := pure("#FFFBEB", "#451A03")     // amber-50 / amber-950
	fg := pure("#78350F", "#FFFBEB")     // amber-900 / amber-50
	border := pure("#FDE68A", "#78350F") // amber-200 / amber-900
	e := components.Alert("Your subscription will expire in 3 days.",
		"Renew now to avoid service interruption or upgrade to a paid plan to continue using the service.",
		components.AlertProps{Icon: triangle})
	e.Style(s.Background(bg)).Style(s.BorderColor(border)).Style(s.TextColor(fg)).Style(s.Width(448))
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			components.Alert("تم الدفع بنجاح",
				"تمت معالجة دفعتك البالغة 29.99 دولارًا. تم إرسال إيصال إلى عنوان بريدك الإلكتروني.",
				components.AlertProps{Icon: checkCircle}).Style(s.Width(448))
			components.Alert("ميزة جديدة متاحة",
				"لقد أضفنا دعم الوضع الداكن. يمكنك تفعيله في إعدادات حسابك.",
				components.AlertProps{Icon: info}).Style(s.Width(448))
		})
	})
}
