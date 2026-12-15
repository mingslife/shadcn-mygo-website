package dropdownmenu

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("dropdown-menu/demo", Demo)
	registry.Add("dropdown-menu/icons", WithIcons)
}
