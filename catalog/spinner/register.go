package spinner

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("spinner/demo", Demo)
	registry.Add("spinner/button", Button)
}
