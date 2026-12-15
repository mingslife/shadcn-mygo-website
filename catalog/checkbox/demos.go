package checkbox

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var terms, disabledOn bool = false, true

func Demo(c *ui.Context) {
	components.CheckboxWithLabel(c, &terms, "Accept terms and conditions", components.CheckboxProps{Title: "Accept terms"})
}

func Disabled(c *ui.Context) {
	components.CheckboxWithLabel(c, &disabledOn, "Accept terms and conditions", components.CheckboxProps{Title: "Checked disabled", Disabled: true})
}
