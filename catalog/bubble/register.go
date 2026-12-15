package bubble

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("bubble/demo", Demo)
	registry.Add("bubble/variants", Variants)
}
