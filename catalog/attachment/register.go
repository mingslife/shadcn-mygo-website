package attachment

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("attachment/demo", Demo)
	registry.Add("attachment/small", Small)
}
