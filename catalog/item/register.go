package item

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("item/demo", Demo)
	registry.Add("item/column", Column)
	registry.Add("item/muted", Muted)
}
