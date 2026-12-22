package menubar

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("menubar/demo", Demo)
	registry.Add("menubar/checkbox", Checkbox)
	registry.Add("menubar/radio", Radio)
	registry.Add("menubar/submenu", Submenu)
	registry.Add("menubar/icons", Icons)
	registry.Add("menubar/rtl", RTL)
}
