package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Link(c *ui.Context) {
	components.Button(c, "Link", components.ButtonProps{Variant: components.ButtonLink})
}
