package main

import (
	"strings"
	"testing"
)

func TestSidebarExamplesHaveIndependentSources(t *testing.T) {
	const root = "../.."
	entries, err := parseRegister("sidebar", root+"/sidebar/register.go")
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
		{"sidebar/demo", "Acme Corp.", "rtlTranslations"},
		{"sidebar/rtl", "rtlTranslations", "Acme Corp."},
	} {
		source := generated[tc.id]
		if !strings.HasPrefix(source, "package example\n") ||
			strings.Contains(source, catalogPath+"/") ||
			!strings.Contains(source, tc.want) ||
			strings.Contains(source, tc.unrelated) {
			t.Errorf("%s: source is missing, non-standalone, or contains unrelated content", tc.id)
		}
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
}
