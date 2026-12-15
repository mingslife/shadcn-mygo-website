package input

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("input/demo", Demo)
	registry.Add("input/disabled", Disabled)
	registry.Add("input/invalid", Invalid)
}
