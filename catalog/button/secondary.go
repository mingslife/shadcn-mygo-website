package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Secondary() {
	components.Button("Secondary", components.ButtonProps{Variant: components.ButtonSecondary})
}
