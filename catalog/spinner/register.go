package spinner

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("spinner/demo", Demo)
	registry.Add("spinner/custom", Custom)
	registry.Add("spinner/size", Size)
	registry.Add("spinner/button", Button)
	registry.Add("spinner/badge", Badge)
	registry.Add("spinner/input-group", InputGroup)
	registry.Add("spinner/empty", Empty)
	registry.Add("spinner/rtl", RTL)
}
