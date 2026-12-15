package alert

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("alert/demo", Demo)
	registry.Add("alert/destructive", Destructive)
}
