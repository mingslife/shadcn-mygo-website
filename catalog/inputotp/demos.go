package inputotp

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	code string
	bad  = "12"
)

// Demo is the docs' OTP: six digit cells split by a dash.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Center().Gap(8).Children(func() {
		components.InputOTP(c, &code, components.InputOTPProps{Separator: 3, Filter: components.InputOTPDigits})
		ui.Text(c, "Enter the 6-digit code.").FontSize(12).
			TextColor(tk.MutedForeground)
	})
}

// Invalid rings the cells with the destructive color.
func Invalid(c *ui.Context) {
	components.InputOTP(c, &bad, components.InputOTPProps{Length: 4, Invalid: true, Filter: components.InputOTPDigits})
}
