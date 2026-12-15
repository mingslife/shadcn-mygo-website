package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Disabled(c *ui.Context) {
	components.Button(c, "Please wait", components.ButtonProps{Disabled: true})
}
