package carousel

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("carousel/demo", Demo)
	registry.Add("carousel/size", Size)
	registry.Add("carousel/spacing", Spacing)
	registry.Add("carousel/orientation", Orientation)
	registry.Add("carousel/api", API)
	registry.Add("carousel/plugin", Plugin)
	registry.Add("carousel/rtl", RTL)
}
