package checkbox

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("checkbox/demo", Demo)
	registry.Add("checkbox/invalid", Invalid)
	registry.Add("checkbox/basic", Basic)
	registry.Add("checkbox/description", Description)
	registry.Add("checkbox/disabled", Disabled)
	registry.Add("checkbox/group", Group)
	registry.Add("checkbox/table", Table)
	registry.Add("checkbox/rtl", RTL)
}
