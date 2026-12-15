package codeblock

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("codeblock/demo", Demo)
	registry.Add("codeblock/diff", Diff)
}
