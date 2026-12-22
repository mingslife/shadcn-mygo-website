package contextmenu

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("context-menu/demo", Demo)
	registry.Add("context-menu/basic", Basic)
	registry.Add("context-menu/submenu", Submenu)
	registry.Add("context-menu/shortcuts", Shortcuts)
	registry.Add("context-menu/groups", Groups)
	registry.Add("context-menu/icons", Icons)
	registry.Add("context-menu/checkboxes", Checkboxes)
	registry.Add("context-menu/radio", Radio)
	registry.Add("context-menu/destructive", Destructive)
	registry.Add("context-menu/sides", Sides)
	registry.Add("context-menu/rtl", RTL)
}
