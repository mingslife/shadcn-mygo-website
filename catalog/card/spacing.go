package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// The --card-spacing options of the docs demo, in DIPs.
var spacingChoices = []struct {
	label string
	value float32
}{{"16px", 16}, {"20px", 20}, {"24px", 24}, {"32px", 32}}

var spacingAt = ui.NewSignal(0)

func Spacing() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		states := make([]*ui.Signal[bool], len(spacingChoices))
		for i := range spacingChoices {
			i := i
			on := ui.NewSignal(spacingAt.Peek() == i)
			states[i] = on
			ui.Watch(on.Get, func(v, _ bool) {
				if !v {
					return
				}
				spacingAt.Set(i)
				for j, o := range states {
					if j != i && o != nil {
						o.Set(false)
					}
				}
			})
		}
		components.ToggleGroup(components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
		}, func() {
			for i, opt := range spacingChoices {
				components.ToggleGroupItem(states[i], opt.label, nil)
			}
		})
		ui.Dynamic(func() {
			loginCard(components.CardProps{Spacing: spacingChoices[spacingAt.Get()].value})
		})
	})
}
