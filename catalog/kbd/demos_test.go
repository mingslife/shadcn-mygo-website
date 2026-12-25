package kbd

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestButtonHasButtonSemantics(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Button()
	}, 320, 140)
	button, ok := tt.AccessByRole(ui.RoleButton, "Accept")
	if !ok {
		t.Fatal("Accept is not exposed as a button")
	}
	if button.Bounds.H != 32 {
		t.Fatalf("button height = %v, want 32", button.Bounds.H)
	}
	if _, ok := tt.Find("⏎"); !ok {
		t.Fatal("keyboard shortcut is missing")
	}
}
