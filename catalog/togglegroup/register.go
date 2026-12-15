package togglegroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("toggle-group/demo", Demo)
	registry.Add("toggle-group/vertical", Vertical)
}
