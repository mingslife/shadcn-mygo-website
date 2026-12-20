package card

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("card/demo", Demo)
	registry.Add("card/small", Small)
	registry.Add("card/spacing", Spacing)
	registry.Add("card/edge-to-edge", EdgeToEdge)
	registry.Add("card/image", Image)
	registry.Add("card/rtl", RTL)
}
