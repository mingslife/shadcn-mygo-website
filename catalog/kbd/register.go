package kbd

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("kbd/demo", Demo)
	registry.Add("kbd/text", InText)
}
