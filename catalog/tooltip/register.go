package tooltip

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("tooltip/demo", Demo)
	registry.Add("tooltip/sides", Sides)
	registry.Add("tooltip/keyboard", Keyboard)
	registry.Add("tooltip/disabled", Disabled)
	registry.Add("tooltip/rtl", RTL)
}
