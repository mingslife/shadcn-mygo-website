package codeblock

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("codeblock/demo", Demo)
	registry.Add("codeblock/basic", Basic)
	registry.Add("codeblock/header", Header)
	registry.Add("codeblock/actions", Actions)
	registry.Add("codeblock/floating", Floating)
	registry.Add("codeblock/line-numbers", LineNumbers)
	registry.Add("codeblock/start-line", StartLine)
	registry.Add("codeblock/wrap", Wrap)
	registry.Add("codeblock/highlighted", Highlighted)
	registry.Add("codeblock/diff", Diff)
	registry.Add("codeblock/height", Height)
	registry.Add("codeblock/show-more", ShowMore)
	registry.Add("codeblock/size", Size)
	registry.Add("codeblock/destructive", Destructive)
	registry.Add("codeblock/trace", Trace)
	registry.Add("codeblock/tabs", Tabs)
	registry.Add("codeblock/message", Message)
	registry.Add("codeblock/rtl", RTL)
}
