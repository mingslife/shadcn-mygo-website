package main

import (
	"strings"
	"testing"
)

func TestTextareaAndToastExamplesStandalone(t *testing.T) {
	const root = "../.."
	for _, pkg := range []struct {
		name  string
		cases []struct{ id, want, unrelated string }
	}{
		{"textarea", []struct{ id, want, unrelated string }{
			{"textarea/demo", "messagePlaceholder", "Send message"},
			{"textarea/field", "Enter your message below.", "Please enter a valid message."},
			{"textarea/disabled", "Disabled: true", "Invalid: true"},
			{"textarea/invalid", "Please enter a valid message.", "Send message"},
			{"textarea/button", "Send message", "Please enter a valid message."},
			{"textarea/rtl", "التعليقات", "Send message"},
		}},
		{"toast", []struct{ id, want, unrelated string }{
			{"toast/demo", "Show Toast", "Create Event"},
			{"toast/types", "Arrive 10 minutes before the event.", "Create Event"},
			{"toast/promise", "Creating event…", "Show Toast"},
		}},
	} {
		entries, err := parseRegister(pkg.name, root+"/"+pkg.name+"/register.go")
		if err != nil {
			t.Fatal(err)
		}
		generated, err := generate(root, entries, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range pkg.cases {
			t.Run(tc.id, func(t *testing.T) {
				source := generated[tc.id]
				if !strings.HasPrefix(source, "package example\n") ||
					strings.Contains(source, catalogPath+"/") ||
					!strings.Contains(source, tc.want) ||
					strings.Contains(source, tc.unrelated) {
					t.Errorf("source is missing, non-standalone, or contains unrelated content: %s", source)
				}
			})
		}
	}
}
