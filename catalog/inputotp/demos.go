package inputotp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	otp "github.com/mingslife/shadcn-mygo/components/inputotp"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var refreshIcon = svg(`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`)

// per-demo state
var (
	demoCode    = ui.NewSignal("123456")
	patternCode = ui.NewSignal("")
	sepCode     = ui.NewSignal("")
	disCode     = ui.NewSignal("123456")
	ctrlCode    = ui.NewSignal("")
	badCode     = ui.NewSignal("000000")
	fourCode    = ui.NewSignal("")
	alnumCode   = ui.NewSignal("")
	formCode    = ui.NewSignal("")
	rtlCode     = ui.NewSignal("123456")
)

// alnum accepts digits and letters, as REGEXP_ONLY_DIGITS_AND_CHARS.
func alnum(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func Demo() {
	otp.Input(demoCode, otp.Props{})
}

func Pattern() {
	components.Field(components.FieldProps{Label: "Digits Only"}, func() ui.Element {
		return otp.Input(patternCode, otp.Props{Title: "Digits Only", Filter: otp.Digits})
	})
}

func Separator() {
	otp.Input(sepCode, otp.Props{Separators: []int{2, 4}})
}

func Disabled() {
	otp.Input(disCode, otp.Props{Separator: 3, Disabled: true})
}

func Controlled() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
		otp.Input(ctrlCode, otp.Props{})
		ui.Dynamic(func() {
			msg := "Enter your one-time password."
			if ctrlCode.Get() != "" {
				msg = "You entered: " + ctrlCode.Get()
			}
			ui.Text(msg).Style(s.FontSize(14), s.TextColor(tk.Foreground))
		})
	})
}

func Invalid() {
	otp.Input(badCode, otp.Props{Separators: []int{2, 4}, Invalid: true})
}

func FourDigits() {
	otp.Input(fourCode, otp.Props{Length: 4, Filter: otp.Digits})
}

func Alphanumeric() {
	otp.Input(alnumCode, otp.Props{Separator: 3, Filter: alnum})
}

func Form() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(448)).Children(func() {
		components.Card(func() {
			components.CardHeader("Verify your login", "Enter the verification code we sent to your email address: m@example.com.")
			components.CardContent(func() {
				ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Width(s.Fill)).Children(func() {
						components.FieldLabel("Verification code", false)
						ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
							components.Button("Resend Code", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeXS, Icon: refreshIcon})
						})
					})
					otp.Input(formCode, otp.Props{
						Title: "Verification code", Separator: 3, CellWidth: 44, CellHeight: 48, FontSize: 20,
					})
					ui.Text("I no longer have access to this email address.").Style(s.FontSize(13), s.TextColor(tk.MutedForeground))
				})
			})
			ui.Column().Style(s.Padding(0, 16, 0, 16), s.Gap(8)).Children(func() {
				components.Button("Verify", components.ButtonProps{}).Style(s.Width(s.Fill))
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
					ui.Text("Having trouble signing in? Contact support").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				})
			})
		})
	})
}

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	labels := []string{"Verification code", "رمز التحقق", "קוד אימות"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			index := 0
			for i, lang := range languages {
				if lang == selected.Get() {
					index = i
				}
			}
			dir := components.DirectionLeftToRight
			if index != 0 {
				dir = components.DirectionRightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					components.Field(components.FieldProps{Label: labels[index]}, func() ui.Element {
						return otp.Input(rtlCode, otp.Props{Title: labels[index]})
					}).Style(s.Width(6 * 36))
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
