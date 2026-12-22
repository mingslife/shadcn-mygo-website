package separator

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("separator/demo", Demo)
	registry.Add("separator/vertical", Vertical)
	registry.Add("separator/menu", Menu)
	registry.Add("separator/list", List)
	registry.Add("separator/rtl", RTL)
}
