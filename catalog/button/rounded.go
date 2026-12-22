package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Rounded() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		// The returned element keeps its handle: chain a full radius on it.
		components.Button("Get Started", components.ButtonProps{}).Style(s.Radius(999))
		components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowUp}).Style(s.Radius(999))
	})
}
