package toast

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("toast/demo", Demo)
	registry.Add("toast/types", Types)
	registry.Add("toast/promise", Promise)
}
