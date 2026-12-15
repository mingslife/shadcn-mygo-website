package pagination

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("pagination/demo", Demo)
	registry.Add("pagination/short", Short)
}
