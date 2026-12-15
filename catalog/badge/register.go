package badge

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("badge/demo", Demo)
	registry.Add("badge/variants", Variants)
}
