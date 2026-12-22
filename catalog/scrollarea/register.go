package scrollarea

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("scroll-area/demo", Demo)
	registry.Add("scroll-area/horizontal", Horizontal)
	registry.Add("scroll-area/rtl", RTL)
}
