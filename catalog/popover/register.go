package popover

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("popover/demo", Demo)
	registry.Add("popover/basic", Basic)
	registry.Add("popover/alignments", Alignments)
	registry.Add("popover/form", Form)
	registry.Add("popover/rtl", RTL)
}
