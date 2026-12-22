package progress

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("progress/demo", Demo)
	registry.Add("progress/label", Label)
	registry.Add("progress/controlled", Controlled)
	registry.Add("progress/rtl", RTL)
}
