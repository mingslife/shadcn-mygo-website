package resizable

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("resizable/demo", Demo)
	registry.Add("resizable/vertical", Vertical)
	registry.Add("resizable/handle", Handle)
	registry.Add("resizable/rtl", RTL)
}
