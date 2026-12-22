package label

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var accept, rtlAccept = ui.NewSignal(false), ui.NewSignal(false)

// Demo is the docs' pair: a checkbox with its label bound by htmlFor.
func Demo() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		box := components.Checkbox(accept, components.CheckboxProps{Title: "Accept terms"})
		lbl := components.Label("Accept terms and conditions", components.LabelProps{})
		components.LabelFor(lbl, box)
	})
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			box := components.Checkbox(rtlAccept, components.CheckboxProps{Title: "قبول الشروط"})
			lbl := components.Label("قبول الشروط والأحكام", components.LabelProps{})
			components.LabelFor(lbl, box)
		})
	})
}
