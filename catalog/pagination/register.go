package pagination

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("pagination/demo", Demo)
	registry.Add("pagination/simple", Simple)
	registry.Add("pagination/icons-only", IconsOnly)
	registry.Add("pagination/rtl", RTL)
}
