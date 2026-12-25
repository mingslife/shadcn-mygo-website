package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Link() {
	components.Button("Link", components.ButtonProps{Variant: components.ButtonLink})
}
