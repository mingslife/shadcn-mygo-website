package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Disabled() {
	components.Button("Please wait", components.ButtonProps{Disabled: true})
}
