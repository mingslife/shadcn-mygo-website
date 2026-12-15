package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Destructive(c *ui.Context) {
	components.Button(c, "Destructive", components.ButtonProps{Variant: components.ButtonDestructive})
}
