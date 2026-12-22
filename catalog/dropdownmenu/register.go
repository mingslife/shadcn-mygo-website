package dropdownmenu

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("dropdown-menu/demo", Demo)
	registry.Add("dropdown-menu/basic", Basic)
	registry.Add("dropdown-menu/submenu", Submenu)
	registry.Add("dropdown-menu/shortcuts", Shortcuts)
	registry.Add("dropdown-menu/icons", WithIcons)
	registry.Add("dropdown-menu/checkboxes", Checkboxes)
	registry.Add("dropdown-menu/checkboxes-icons", CheckboxesIcons)
	registry.Add("dropdown-menu/radio-group", RadioGroup)
	registry.Add("dropdown-menu/radio-icons", RadioIcons)
	registry.Add("dropdown-menu/destructive", Destructive)
	registry.Add("dropdown-menu/avatar", Avatar)
	registry.Add("dropdown-menu/complex", Complex)
	registry.Add("dropdown-menu/rtl", RTL)
}
