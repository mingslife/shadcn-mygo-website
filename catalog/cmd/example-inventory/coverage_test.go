package main

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"sort"
	"strconv"
	"testing"

	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func TestGeneratedCoverage(t *testing.T) {
	file, err := os.Open("../../example-sources.json")
	if err != nil {
		t.Fatalf("complete generated resource is required; run go run ./cmd/example-inventory -generate -out example-sources.json from catalog: %v", err)
	}
	defer file.Close()
	sources := map[string]string{}
	if err := json.NewDecoder(file).Decode(&sources); err != nil {
		t.Fatal(err)
	}
	var names []string
	for name, text := range sources {
		names = append(names, name)
		f, err := parser.ParseFile(token.NewFileSet(), name+".go", text, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil || path == catalogPath || isCatalog(path) {
				t.Fatalf("%s: invalid or catalog import %s", name, spec.Path.Value)
			}
		}
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, registry.Names()) {
		t.Fatalf("generated IDs differ from runtime registry: generated %v; runtime %v", names, registry.Names())
	}
}
