package togglegroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("toggle-group/demo", Demo)
	registry.Add("toggle-group/outline", Outline)
	registry.Add("toggle-group/sizes", Sizes)
	registry.Add("toggle-group/spacing", Spacing)
	registry.Add("toggle-group/vertical", Vertical)
	registry.Add("toggle-group/disabled", Disabled)
	registry.Add("toggle-group/font-weight", FontWeight)
	registry.Add("toggle-group/rtl", RTL)
}
