package tabs

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("tabs/demo", Demo)
	registry.Add("tabs/line", Line)
	registry.Add("tabs/vertical", Vertical)
	registry.Add("tabs/disabled", Disabled)
	registry.Add("tabs/icons", Icons)
	registry.Add("tabs/rtl", RTL)
}
