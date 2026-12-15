package selectui

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("select/demo", Demo)
	registry.Add("select/scrollable", Scrollable)
}
