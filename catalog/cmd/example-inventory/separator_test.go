package main

import (
	"strings"
	"testing"
)

func TestSeparatorExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packages[catalogPath+"/separator"], packages)
	if err != nil {
		t.Fatal(err)
	}
	generated := make(map[string]string)
	for _, name := range []string{"Demo", "Vertical", "Menu", "List", "RTL"} {
		source, err := flatten(p, entry{Function: name}, packages)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if name == "Menu" && !strings.Contains(source, "viewport.Width()") {
			t.Fatal("menu source lacks the viewport reader")
		}
		generated["separator/"+name] = source
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
