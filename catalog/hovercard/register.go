package hovercard

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("hover-card/demo", Demo)
	registry.Add("hover-card/sides", Sides)
	registry.Add("hover-card/rtl", RTL)
}
