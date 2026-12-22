package sidebar

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDocsPreviewViewport(t *testing.T) {
	resetDemo()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { Demo() })
	}, float32(638), float32(560))
	for _, label := range []string{"Acme Inc", "Playground", "shadcn"} {
		b, ok := tt.Find(label)
		if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > 638 || b.Y+b.H > 560 {
			t.Fatalf("%q outside viewport: %v, found %v", label, b, ok)
		}
	}
	teamButton, ok := tt.AccessByRole(ui.RoleButton, "Switch team")
	if !ok || teamButton.Bounds.X > 12 || teamButton.Bounds.Y > 12 {
		t.Fatalf("sidebar is inset from the canvas: %+v", teamButton.Bounds)
	}
	accountButton, ok := tt.AccessByRole(ui.RoleButton, "Open account menu")
	if !ok || accountButton.Bounds.Y+accountButton.Bounds.H < 548 {
		t.Fatalf("sidebar does not fill the canvas height: %+v", accountButton.Bounds)
	}
	if err := tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !collapsed.Get() {
		t.Fatal("sidebar did not collapse in docs preview")
	}
}
