package resizable

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("resizable/demo", Demo)
	registry.Add("resizable/vertical", Vertical)
}
