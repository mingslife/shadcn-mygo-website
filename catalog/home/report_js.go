//go:build js

package home

import "syscall/js"

// reportHeight tells the embedding home page how tall the wall is, so its
// iframe grows to the content instead of scaling the canvas down on narrow
// screens.
func reportHeight(h float32) {
	global := js.Global()
	parent := global.Get("parent")
	if parent.IsUndefined() || parent.IsNull() || parent.Equal(global) {
		return
	}
	parent.Call("postMessage", map[string]any{
		"source": "mygo-home",
		"height": float64(h),
	}, global.Get("location").Get("origin").String())
}
