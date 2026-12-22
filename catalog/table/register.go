package table

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("table/demo", Demo)
	registry.Add("table/footer", FooterExample)
	registry.Add("table/actions", Actions)
	registry.Add("table/rtl", RTL)
}
