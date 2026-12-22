//go:build js

package home

import "syscall/js"

// reportHeight tells the embedding home page how tall the wall is at the
// width it was laid out for, so its iframe can size to the content.
func reportHeight(width, h float32) {
	global := js.Global()
	parent := global.Get("parent")
	if parent.IsUndefined() || parent.IsNull() || parent.Equal(global) {
		return
	}
	parent.Call("postMessage", map[string]any{
		"source": "mygo-home",
		"width":  float64(width),
		"height": float64(h),
	}, global.Get("location").Get("origin").String())
}
