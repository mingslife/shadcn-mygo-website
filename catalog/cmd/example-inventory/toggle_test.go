package main

import (
	"strings"
	"testing"
)

func TestToggleExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	generated := make(map[string]string)
	for pkg, names := range map[string][]string{
		"toggle":      {"Demo", "Outline", "Text", "Sizes", "Disabled", "RTL"},
		"togglegroup": {"Demo", "Outline", "Sizes", "Spacing", "Vertical", "Disabled", "FontWeight", "RTL"},
	} {
		p, err := loadPackage(packages[catalogPath+"/"+pkg], packages)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			text, err := flatten(p, entry{Function: name}, packages)
			if err != nil {
				t.Fatalf("%s/%s: %v", pkg, name, err)
			}
			generated[pkg+"/"+name] = text
		}
	}
	for _, identifier := range []string{"rtlBookmark", "outlineItalic", "textItalic"} {
		if strings.Contains(generated["toggle/Demo"], identifier) {
			t.Errorf("toggle demo unexpectedly includes %s", identifier)
		}
	}
	for _, identifier := range []string{"vBold", "fontWeight", "rtlSel"} {
		if strings.Contains(generated["togglegroup/Demo"], identifier) {
			t.Errorf("toggle group demo unexpectedly includes %s", identifier)
		}
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
