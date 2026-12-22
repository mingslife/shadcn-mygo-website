package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// The --card-spacing options of the docs demo, in DIPs.
var spacingChoices = []struct {
	label string
	value float32
}{{"16px", 16}, {"20px", 20}, {"24px", 24}, {"32px", 32}}

var spacingAt = 0

func Spacing(c *ui.Context) {
	ui.Column(c).Gap(16).Children(func() {
		components.ToggleGroup(c, components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
		}, func() {
			for i, opt := range spacingChoices {
				i := i
				on := spacingAt == i
				if components.ToggleGroupItem(c, &on, opt.label, nil).Changed() && on {
					spacingAt = i
					c.Invalidate()
				}
			}
		})
		loginCard(c, components.CardProps{Spacing: spacingChoices[spacingAt].value})
	})
}
