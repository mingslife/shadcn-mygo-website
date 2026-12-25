//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/egoist/mygo"
)

// init publishes the demo switcher to the preview page; the page reuses this
// runtime's window for every demo it shows.
func init() {
	js.Global().Set("mygoSetDemo", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		name := args[0].String()
		mygo.App.WhenReady(func() { showDemo(name) })
		return nil
	}))
}

// demoOpenedHook tells the preview page the first window is up, so it can send
// pending demo switches.
func demoOpenedHook() {
	if cb := js.Global().Get("__mygoBooted"); cb.Type() == js.TypeFunction {
		cb.Invoke()
	}
}

// demoShownHook tells the preview page which demo the window now shows.
func demoShownHook(name string) {
	if cb := js.Global().Get("__mygoShown"); cb.Type() == js.TypeFunction {
		cb.Invoke(name)
	}
}
