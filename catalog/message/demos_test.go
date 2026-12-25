package message

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesRender(t *testing.T) {
	for _, tc := range []struct {
		name string
		demo func()
		text string
	}{
		{"demo", Demo, "Delivered"},
		{"avatar", Avatar, "Can you share the exact error?"},
		{"group", Group, "I checked the registry addresses."},
		{"header-footer", HeaderFooter, "Olivia"},
		{"actions", Actions, "Failed to send"},
		{"attachment", AttachmentDemo, "sales-dashboard.pdf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() { theme.Apply(); tc.demo() }, 640, 800)
			if !tt.HasText(tc.text) {
				t.Fatalf("missing %q", tc.text)
			}
			if tc.name == "actions" {
				for _, name := range []string{"Copy", "Like", "Dislike", "Retry"} {
					if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
						t.Errorf("missing accessible button %q", name)
					}
				}
			}
		})
	}
}
