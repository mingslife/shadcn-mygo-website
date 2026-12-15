package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	components.Button(c, "Button", components.ButtonProps{Icon: arrowUp})
}
