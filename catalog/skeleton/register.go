package skeleton

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("skeleton/demo", Demo)
	registry.Add("skeleton/card", Card)
}
