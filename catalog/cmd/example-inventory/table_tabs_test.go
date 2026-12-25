package main

import (
	"strings"
	"testing"
)

func TestTableAndTabsIndependentSources(t *testing.T) {
	const root = "../.."
	for _, tc := range []struct {
		pkg   string
		count int
	}{{"table", 4}, {"tabs", 6}} {
		t.Run(tc.pkg, func(t *testing.T) {
			entries, err := parseRegister(tc.pkg, root+"/"+tc.pkg+"/register.go")
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != tc.count {
				t.Fatalf("got %d examples, want %d", len(entries), tc.count)
			}
			generated, err := generate(root, entries, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				source := generated[e.Name]
				if !strings.HasPrefix(source, "package example\n") ||
					strings.Contains(source, catalogPath+"/") ||
					!strings.Contains(source, "func "+e.Function+"()") {
					t.Errorf("%s: source is missing or not standalone", e.Name)
				}
			}
			if err := verifyGenerated(root, generated); err != nil {
				t.Fatal(err)
			}
		})
	}
}
