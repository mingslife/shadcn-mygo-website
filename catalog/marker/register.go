package marker

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("marker/demo", Demo)
	registry.Add("marker/variants", Variants)
	registry.Add("marker/status", Status)
	registry.Add("marker/shimmer", Shimmer)
	registry.Add("marker/separator", Separator)
	registry.Add("marker/border", Border)
	registry.Add("marker/icon", Icon)
	registry.Add("marker/link-button", LinkButton)
}
