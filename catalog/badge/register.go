package badge

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("badge/demo", Demo)
	registry.Add("badge/variants", Variants)
	registry.Add("badge/icon", Icon)
	registry.Add("badge/spinner", Spinner)
	registry.Add("badge/link", Link)
	registry.Add("badge/colors", Colors)
	registry.Add("badge/rtl", RTL)
}
