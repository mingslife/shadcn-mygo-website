package toast

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	if components.Button(c, "Show Toast", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		components.ToastShow(c, "Scheduled", "Friday, February 10, 2026 at 5:57 PM")
	}
	components.ToastHost(c)
}
