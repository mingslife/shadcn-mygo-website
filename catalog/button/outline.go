package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Outline() {
	components.Button("Outline", components.ButtonProps{Variant: components.ButtonOutline})
}
