package main

import "testing"

func TestTooltipAndTraceExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	generated := make(map[string]string)
	for _, pkg := range []string{"tooltip", "trace"} {
		p, err := loadPackage(packages[catalogPath+"/"+pkg], packages)
		if err != nil {
			t.Fatal(err)
		}
		entries, err := parseRegister(pkg, root+"/"+pkg+"/register.go")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			generated[e.Name], err = flatten(p, e, packages)
			if err != nil {
				t.Fatalf("%s: %v", e.Name, err)
			}
		}
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
