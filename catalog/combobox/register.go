package combobox

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("combobox/demo", Demo)
	registry.Add("combobox/basic", Basic)
	registry.Add("combobox/multiple", Multiple)
	registry.Add("combobox/clear", Clear)
	registry.Add("combobox/groups", Groups)
	registry.Add("combobox/custom", Custom)
	registry.Add("combobox/invalid", Invalid)
	registry.Add("combobox/disabled", Disabled)
	registry.Add("combobox/auto-highlight", AutoHighlight)
	registry.Add("combobox/popup", Popup)
	registry.Add("combobox/input-group", InputGroup)
	registry.Add("combobox/rtl", RTL)
}
