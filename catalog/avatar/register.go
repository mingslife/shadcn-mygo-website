package avatar

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("avatar/demo", Demo)
	registry.Add("avatar/sizes", Sizes)
}
