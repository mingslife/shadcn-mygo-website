package slider

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("slider/demo", Demo)
	registry.Add("slider/range", Range)
	registry.Add("slider/multiple", Multiple)
	registry.Add("slider/vertical", Vertical)
	registry.Add("slider/controlled", Controlled)
	registry.Add("slider/disabled", Disabled)
	registry.Add("slider/rtl", RTL)
}
