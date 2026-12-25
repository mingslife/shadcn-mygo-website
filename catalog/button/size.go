package button

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Size() {
	ui.Row().Style(style.Gap(32)).Children(func() {
		for _, s := range []struct {
			label string
			size  components.ButtonSize
			icon  components.ButtonSize
		}{
			{"Extra Small", components.ButtonSizeXS, components.ButtonSizeIconXS},
			{"Small", components.ButtonSizeSM, components.ButtonSizeIconSM},
			{"Default", components.ButtonSizeDefault, components.ButtonSizeIcon},
			{"Large", components.ButtonSizeLG, components.ButtonSizeIconLG},
		} {
			s := s
			ui.Row().Style(style.Gap(8)).Children(func() {
				components.Button(s.label, components.ButtonProps{Variant: components.ButtonOutline, Size: s.size})
				components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: s.icon, Icon: arrowUpRight, Title: "Submit"})
			})
		}
	})
}
