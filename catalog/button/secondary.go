package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Secondary(c *ui.Context) {
	components.Button(c, "Secondary", components.ButtonProps{Variant: components.ButtonSecondary})
}
