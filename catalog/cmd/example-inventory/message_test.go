package main

import (
	"strings"
	"testing"
)

func TestMessageExamplesStandalone(t *testing.T) {
	root := "../.."
	entries, err := parseRegister("message", root+"/message/register.go")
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
		{"message/demo", "Deploying to prod", "Failed to send"},
		{"message/avatar", "dependency installation", "Delivered"},
		{"message/group", "registry addresses", "Failed to send"},
		{"message/header-footer", "Olivia", "Failed to send"},
		{"message/actions", "Failed to send", "Delivered"},
		{"message/attachment", "sales-dashboard.pdf", "Delivered"},
	} {
		source := generated[tc.id]
		if !strings.HasPrefix(source, "package example\n") ||
			strings.Contains(source, catalogPath+"/") ||
			strings.Contains(source, "//go:embed") ||
			!strings.Contains(source, tc.want) ||
			strings.Contains(source, tc.unrelated) {
			t.Errorf("%s: source is missing, non-standalone, or contains unrelated content", tc.id)
		}
	}
}
