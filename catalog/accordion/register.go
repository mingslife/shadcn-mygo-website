package accordion

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("accordion/demo", Demo)
	registry.Add("accordion/basic", Basic)
	registry.Add("accordion/multiple", Multiple)
	registry.Add("accordion/disabled", Disabled)
	registry.Add("accordion/borders", Borders)
	registry.Add("accordion/card", Card)
	registry.Add("accordion/rtl", RTL)
}
