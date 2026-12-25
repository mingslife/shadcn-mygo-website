package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Destructive() {
	components.Button("Destructive", components.ButtonProps{Variant: components.ButtonDestructive})
}
