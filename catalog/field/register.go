package field

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("field/demo", Demo)
	registry.Add("field/invalid", Invalid)
}
