// Package registry maps demo names like "button/default" to their views, for
// the catalog window and the WebAssembly previews.
package registry

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"
)

var demos = map[string]func(c *ui.Context){}

func Add(name string, view func(c *ui.Context)) {
	if _, ok := demos[name]; ok {
		panic(fmt.Sprintf("registry: demo %q added twice", name))
	}
	demos[name] = view
}

func Get(name string) (func(c *ui.Context), bool) {
	v, ok := demos[name]
	return v, ok
}

func Names() []string {
	names := make([]string, 0, len(demos))
	for n := range demos {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
