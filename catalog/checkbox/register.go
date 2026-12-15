package checkbox

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("checkbox/demo", Demo)
	registry.Add("checkbox/disabled", Disabled)
}
