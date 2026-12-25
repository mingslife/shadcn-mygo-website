package main

import (
	"strings"
	"testing"
)

func TestSpinnerExamplesStandalone(t *testing.T) {
	const root = "../.."
	entries, err := parseRegister("spinner", root+"/spinner/register.go")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := generate(root, entries, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, want, unrelated string
	}{
		{"spinner/demo", "Processing payment...", "Validating..."},
		{"spinner/custom", "SpinnerWith(loader)", "Processing payment..."},
		{"spinner/size", "[]float32{12, 16, 24, 32}", "Validating..."},
		{"spinner/button", "Please wait", "Syncing"},
		{"spinner/badge", "Syncing", "Please wait"},
		{"spinner/input-group", "Validating...", "Processing payment..."},
		{"spinner/empty", "Processing your request", "Validating..."},
		{"spinner/rtl", "جاري معالجة الدفع", "Validating..."},
	} {
		source := generated[tc.id]
		if !strings.HasPrefix(source, "package example\n") ||
			strings.Contains(source, catalogPath+"/") ||
			!strings.Contains(source, tc.want) ||
			strings.Contains(source, tc.unrelated) {
			t.Errorf("%s: source is missing, non-standalone, or contains unrelated content", tc.id)
		}
	}
}
