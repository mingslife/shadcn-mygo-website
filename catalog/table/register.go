package table

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("table/demo", Demo)
	registry.Add("table/selected", Selected)
}
