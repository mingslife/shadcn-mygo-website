package label

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var accept bool

func Demo(c *ui.Context) {
	components.CheckboxWithLabel(c, &accept, "Accept terms and conditions", components.CheckboxProps{Title: "Accept terms"})
}
