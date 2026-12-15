package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Outline(c *ui.Context) {
	components.Button(c, "Outline", components.ButtonProps{Variant: components.ButtonOutline})
}
