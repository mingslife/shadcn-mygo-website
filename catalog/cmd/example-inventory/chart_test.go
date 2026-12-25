package main

import (
	"strings"
	"testing"
)

func TestChartExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packages[catalogPath+"/chart"], packages)
	if err != nil {
		t.Fatal(err)
	}

	generated := make(map[string]string)
	for _, tc := range []struct {
		name, function string
		legend         bool
	}{
		{"chart/example", "Example", false},
		{"chart/example-grid", "ExampleGrid", false},
		{"chart/example-axis", "ExampleAxis", false},
		{"chart/example-tooltip", "ExampleTooltip", false},
		{"chart/example-legend", "ExampleLegend", true},
	} {
		source, err := flatten(p, entry{Function: tc.function}, packages)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := strings.Contains(source, "components.ChartLegend("); got != tc.legend {
			t.Errorf("%s: legend present = %t, want %t", tc.name, got, tc.legend)
		}
		generated[tc.name] = source
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
