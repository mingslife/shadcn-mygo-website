package sheet

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("sheet/demo", Demo)
	registry.Add("sheet/left", Left)
}
