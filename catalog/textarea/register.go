package textarea

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("textarea/demo", Demo)
	registry.Add("textarea/plain", Plain)
	registry.Add("textarea/auto-grow", AutoGrow)
	registry.Add("textarea/fixed", Fixed)
}
