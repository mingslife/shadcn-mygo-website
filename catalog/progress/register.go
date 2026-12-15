package progress

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("progress/demo", Demo)
	registry.Add("progress/animated", Animated)
}
