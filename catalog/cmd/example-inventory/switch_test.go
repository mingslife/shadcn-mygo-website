package main

import "testing"

func TestSwitchExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packages[catalogPath+"/switchui"], packages)
	if err != nil {
		t.Fatal(err)
	}
	generated := make(map[string]string)
	for _, name := range []string{"Demo", "Description", "ChoiceCard", "Disabled", "Invalid", "Sizes", "RTL"} {
		source, err := flatten(p, entry{Function: name}, packages)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		generated["switch/"+name] = source
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
