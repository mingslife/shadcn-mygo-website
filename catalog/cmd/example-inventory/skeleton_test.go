package main

import (
	"strings"
	"testing"
)

func TestSkeletonExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	entries, err := parseRegister("skeleton", root+"/skeleton/register.go")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := generate(root, entries, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(generated) != 7 {
		t.Fatalf("got %d examples, want 7", len(generated))
	}
	for _, e := range entries {
		source := generated[e.Name]
		if !strings.HasPrefix(source, "package example\n") ||
			strings.Contains(source, catalogPath+"/") ||
			!strings.Contains(source, "func "+e.Function+"()") {
			t.Errorf("%s: source is missing or not standalone", e.Name)
		}
	}
	if !strings.Contains(generated["skeleton/rtl"], "func hero()") {
		t.Error("RTL source is missing its hero helper")
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
