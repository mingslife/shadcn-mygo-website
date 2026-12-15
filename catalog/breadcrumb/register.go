package breadcrumb

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("breadcrumb/demo", Demo)
	registry.Add("breadcrumb/ellipsis", Ellipsis)
}
