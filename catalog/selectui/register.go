package selectui

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("select/demo", Demo)
	registry.Add("select/align-item", AlignItem)
	registry.Add("select/groups", Groups)
	registry.Add("select/scrollable", Scrollable)
	registry.Add("select/disabled", Disabled)
	registry.Add("select/invalid", Invalid)
	registry.Add("select/rtl", RTL)
}
