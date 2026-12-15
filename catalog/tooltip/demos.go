package tooltip

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	b := components.Button(c, "Hover me", components.ButtonProps{Variant: components.ButtonOutline, Title: "Add to library"})
	components.Tooltip(c, b, "Add to library")
}
