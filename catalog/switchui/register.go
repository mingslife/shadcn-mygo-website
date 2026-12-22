package switchui

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("switch/demo", Demo)
	registry.Add("switch/small", Small)
	registry.Add("switch/description", Description)
	registry.Add("switch/choice-card", ChoiceCard)
	registry.Add("switch/disabled", Disabled)
	registry.Add("switch/invalid", Invalid)
	registry.Add("switch/sizes", Sizes)
	registry.Add("switch/rtl", RTL)
}
