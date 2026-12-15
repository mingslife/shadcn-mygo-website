package toggle

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("toggle/demo", Demo)
	registry.Add("toggle/outline", Outline)
}
