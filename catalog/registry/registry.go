// Package registry maps demo names like "button/default" to their views, for
// the catalog window and the WebAssembly previews.
package registry

import (
	"fmt"
	"sort"
)

var demos = map[string]func(){}

func Add(name string, view func()) {
	if _, ok := demos[name]; ok {
		panic(fmt.Sprintf("registry: demo %q added twice", name))
	}
	demos[name] = view
}

func Get(name string) (func(), bool) {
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
