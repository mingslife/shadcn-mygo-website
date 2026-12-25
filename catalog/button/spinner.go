package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Spinner() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		components.Button("Generating", components.ButtonProps{Variant: components.ButtonOutline, Disabled: true, Spinner: true})
		components.Button("Downloading", components.ButtonProps{Variant: components.ButtonSecondary, Disabled: true, Spinner: true, SpinnerEnd: true})
	})
}
