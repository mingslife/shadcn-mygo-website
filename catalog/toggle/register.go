package toggle

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("toggle/demo", Demo)
	registry.Add("toggle/outline", Outline)
	registry.Add("toggle/text", Text)
	registry.Add("toggle/sizes", Sizes)
	registry.Add("toggle/disabled", Disabled)
	registry.Add("toggle/rtl", RTL)
}
