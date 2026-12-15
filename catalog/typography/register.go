package typography

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("typography/demo", Demo)
	registry.Add("typography/headings", Headings)
	registry.Add("typography/text", Text)
}
