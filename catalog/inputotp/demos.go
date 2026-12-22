package inputotp

import (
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
	demoCode    = "123456"
	patternCode string
	sepCode     string
	disCode     = "123456"
	ctrlCode    string
	badCode     = "000000"
	fourCode    string
	alnumCode   string
	formCode    string
	rtlCode     = "123456"
)

// alnum accepts digits and letters, as REGEXP_ONLY_DIGITS_AND_CHARS.
func alnum(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func Demo(c *ui.Context) {
	otp.Input(c, &demoCode, otp.Props{})
}

func Pattern(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Digits Only"}, func() ui.Element {
		return otp.Input(c, &patternCode, otp.Props{Title: "Digits Only", Filter: otp.Digits})
	})
}

func Separator(c *ui.Context) {
	otp.Input(c, &sepCode, otp.Props{Separators: []int{2, 4}})
}

func Disabled(c *ui.Context) {
	otp.Input(c, &disCode, otp.Props{Separator: 3, Disabled: true})
}

func Controlled(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Center().Gap(8).Children(func() {
		otp.Input(c, &ctrlCode, otp.Props{})
		msg := "Enter your one-time password."
		if ctrlCode != "" {
			msg = "You entered: " + ctrlCode
		}
		ui.Text(c, msg).FontSize(14).TextColor(tk.Foreground)
	})
}

func Invalid(c *ui.Context) {
	otp.Input(c, &badCode, otp.Props{Separators: []int{2, 4}, Invalid: true})
}

func FourDigits(c *ui.Context) {
	otp.Input(c, &fourCode, otp.Props{Length: 4, Filter: otp.Digits})
}

func Alphanumeric(c *ui.Context) {
	otp.Input(c, &alnumCode, otp.Props{Separator: 3, Filter: alnum})
}

func Form(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(448).Children(func() {
		components.Card(c, func() {
			components.CardHeader(c, "Verify your login", "Enter the verification code we sent to your email address: m@example.com.")
			components.CardContent(c, func() {
				ui.Column(c).Gap(6).AlignItems(ui.Start).Children(func() {
					ui.Row(c).Center().FillWidth().Children(func() {
						components.FieldLabel(c, "Verification code", false)
						ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
							components.Button(c, "Resend Code", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeXS, Icon: refreshIcon})
						})
					})
					otp.Input(c, &formCode, otp.Props{
						Title: "Verification code", Separator: 3, CellWidth: 44, CellHeight: 48, FontSize: 20,
					})
					ui.Text(c, "I no longer have access to this email address.").FontSize(13).TextColor(tk.MutedForeground)
				})
			})
			ui.Column(c).PaddingX(16).Gap(8).Children(func() {
				components.Button(c, "Verify", components.ButtonProps{}).FillWidth()
				ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
					ui.Text(c, "Having trouble signing in? Contact support").FontSize(14).TextColor(tk.MutedForeground)
				})
			})
		})
	})
}

func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	labels := []string{"Verification code", "رمز التحقق", "קוד אימות"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index := 0
		for i, lang := range languages {
			if lang == *selected {
				index = i
			}
		}
		dir := components.DirectionLeftToRight
		if index != 0 {
			dir = components.DirectionRightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				components.Field(c, components.FieldProps{Label: labels[index]}, func() ui.Element {
					return otp.Input(c, &rtlCode, otp.Props{Title: labels[index]})
				}).Width(6 * 36)
			})
		}).FillWidth().Grow(1)
	})
}
