package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Ghost(c *ui.Context) {
	components.Button(c, "Ghost", components.ButtonProps{Variant: components.ButtonGhost})
}
