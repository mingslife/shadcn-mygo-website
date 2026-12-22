package trace

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("trace/demo", Demo)
	registry.Add("trace/static", Static)
	registry.Add("trace/status", Status)
	registry.Add("trace/description", Description)
	registry.Add("trace/collapsible", Collapsible)
	registry.Add("trace/open", Open)
	registry.Add("trace/link", Link)
	registry.Add("trace/dialog", Dialog)
	registry.Add("trace/sheet", Sheet)
	registry.Add("trace/group", Group)
	registry.Add("trace/sources", Sources)
	registry.Add("trace/steps", Steps)
	registry.Add("trace/commit", Commit)
	registry.Add("trace/turn", Turn)
	registry.Add("trace/thinking", Thinking)
	registry.Add("trace/tool-calls", ToolCalls)
}
