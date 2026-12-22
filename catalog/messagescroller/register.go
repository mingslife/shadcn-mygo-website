package messagescroller

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("message-scroller/demo", Demo)
	registry.Add("message-scroller/anchoring", Anchoring)
	registry.Add("message-scroller/group-chat", GroupChat)
	registry.Add("message-scroller/previous-context", PreviousContext)
	registry.Add("message-scroller/streaming", Streaming)
	registry.Add("message-scroller/opening-position", OpeningPosition)
	registry.Add("message-scroller/load-history", LoadHistory)
	registry.Add("message-scroller/animation", Animation)
	registry.Add("message-scroller/commands", Commands)
	registry.Add("message-scroller/visibility", Visibility)
	registry.Add("message-scroller/scrollable", Scrollable)
}
