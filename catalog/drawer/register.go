package drawer

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("drawer/demo", Demo)
	registry.Add("drawer/sides", Position)
	registry.Add("drawer/swipe-handle", SwipeHandle)
	registry.Add("drawer/nested", Nested)
	registry.Add("drawer/non-modal", NonModal)
	registry.Add("drawer/snap-points", SnapPoints)
	registry.Add("drawer/dialog", Responsive)
}
