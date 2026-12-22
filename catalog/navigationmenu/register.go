package navigationmenu

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("navigation-menu/demo", Demo)
	registry.Add("navigation-menu/rtl", RTL)
}
