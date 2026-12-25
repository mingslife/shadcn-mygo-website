package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func WithIcon() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		components.Button("New Branch", components.ButtonProps{Variant: components.ButtonOutline, Icon: gitBranch})
		components.Button("Fork", components.ButtonProps{Variant: components.ButtonOutline, Icon: gitFork, IconEnd: true})
	})
}
