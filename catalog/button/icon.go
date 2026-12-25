package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

func Icon() {
	components.Button("", components.ButtonProps{
		Variant: components.ButtonOutline,
		Size:    components.ButtonSizeIcon,
		Icon:    circleFadingArrowUp,
		Title:   "Upgrade",
	})
}
