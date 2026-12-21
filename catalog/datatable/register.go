package datatable

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("datatable/demo", Demo)
	registry.Add("datatable/pagination", Pagination)
	registry.Add("datatable/rtl", RTL)
}
