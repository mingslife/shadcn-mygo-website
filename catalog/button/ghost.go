package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Ghost() {
	components.Button("Ghost", components.ButtonProps{Variant: components.ButtonGhost})
}
