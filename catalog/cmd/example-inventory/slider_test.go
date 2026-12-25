package main

import "testing"

func TestSliderExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packages[catalogPath+"/slider"], packages)
	if err != nil {
		t.Fatal(err)
	}
	generated := make(map[string]string)
	for _, name := range []string{"Demo", "Range", "Multiple", "Vertical", "Controlled", "Disabled", "RTL"} {
		source, err := flatten(p, entry{Function: name}, packages)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		generated["slider/"+name] = source
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
