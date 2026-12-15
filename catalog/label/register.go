package label

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("label/demo", Demo)
	registry.Add("label/for", For)
}
