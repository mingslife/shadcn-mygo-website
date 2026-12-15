package alert

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var checkCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))

var alertCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

func Demo(c *ui.Context) {
	components.Alert(c, "Account updated", "Your profile has been updated successfully.", components.AlertProps{Icon: checkCircle}).Width(420)
}

func Destructive(c *ui.Context) {
	components.Alert(c, "Payment failed", "Your payment could not be processed. Please try again.", components.AlertProps{Variant: components.AlertDestructive, Icon: alertCircle}).Width(420)
}
