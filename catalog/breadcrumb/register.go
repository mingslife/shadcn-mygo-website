package breadcrumb

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("breadcrumb/demo", Demo)
	registry.Add("breadcrumb/basic", Basic)
	registry.Add("breadcrumb/separator", Separator)
	registry.Add("breadcrumb/dropdown", Dropdown)
	registry.Add("breadcrumb/collapsed", Collapsed)
	registry.Add("breadcrumb/link", Link)
	registry.Add("breadcrumb/rtl", RTL)
}
