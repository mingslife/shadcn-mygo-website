package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Rounded(c *ui.Context) {
	// The returned element keeps its handle: chain a full radius on it.
	components.Button(c, "Get Started", components.ButtonProps{Icon: arrowUp}).Radius(999)
}
