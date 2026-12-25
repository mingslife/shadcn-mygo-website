package dialog

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name, trigger string, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("dialog/" + name)
	if !ok {
		t.Fatalf("missing demo %s", name)
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(638), float32(height))
	click(t, tt, trigger)
	return tt
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
}

func TestProfile(t *testing.T) {
	tt := preview(t, "demo", "Open Dialog", 440)
	username, ok := tt.AccessByRole(ui.RoleTextField, "Username")
	if !ok || username.Value != "@peduarte" {
		t.Fatalf("unexpected username: %q", username.Value)
	}
	for _, action := range []string{"Cancel", "Save changes"} {
		name, ok := tt.AccessByRole(ui.RoleTextField, "Name")
		if !ok || name.Value != "Pedro Duarte" {
			t.Fatalf("expected the original name before %s, got %q", action, name.Value)
		}
		tt.ClickAt(ui.Point{X: name.Bounds.X + 12, Y: name.Bounds.Y + 12})
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("Alice")
		click(t, tt, action)
		if tt.HasText("Edit profile") {
			t.Fatalf("%s did not close the dialog", action)
		}
		click(t, tt, "Open Dialog")
	}
	if name, _ := tt.AccessByRole(ui.RoleTextField, "Name"); name.Value != "Alice" {
		t.Fatalf("saved name: %q", name.Value)
	}
}

func TestRTL(t *testing.T) {
	tt := preview(t, "rtl", "فتح الحوار", 440)
	cancel, ok := tt.Find("إلغاء")
	save, found := tt.Find("حفظ التغييرات")
	if !ok || !found || save.X >= cancel.X || save.X > 220 {
		t.Fatalf("expected mirrored footer: save %v, cancel %v", save, cancel)
	}
	click(t, tt, "إلغاء")
	if tt.HasText("تعديل الملف الشخصي") {
		t.Fatal("cancel did not dismiss the RTL dialog")
	}
}

func TestCloseButtons(t *testing.T) {
	tt := preview(t, "close-button", "Share", 320)
	link, ok := tt.AccessByRole(ui.RoleTextField, "Link")
	if !ok || !link.ReadOnly || link.Value != "https://ui.shadcn.com/docs/installation" {
		t.Fatalf("expected read-only share link, got %q", link.Value)
	}
	close, ok := tt.Find("Close")
	if !ok || close.Y <= link.Bounds.Y || close.X > 200 {
		t.Fatalf("expected bottom-left Close, got %v", close)
	}
	click(t, tt, "Close")
	if tt.HasText("Share link") {
		t.Fatal("footer button did not close the dialog")
	}

	tt = preview(t, "no-close-button", "No Close Button", 288)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "No Close Button"); !ok {
		t.Fatal("dialog did not open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("unexpected close button")
	}
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "No Close Button"); ok {
		t.Fatal("backdrop click did not dismiss dialog")
	}
}

func TestScroll(t *testing.T) {
	for _, tc := range []struct {
		name, title, description string
		height                   int
	}{
		{"sticky-footer", "Sticky Footer", "This dialog has a sticky footer that stays visible while the content scrolls.", 500},
		{"scrollable-content", "Scrollable Content", "This is a dialog with scrollable content.", 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := preview(t, tc.name, tc.title, tc.height)
			header, ok := tt.Find(tc.description)
			body, found := tt.Find(paragraph)
			if !ok || !found || header.Y < 0 || body.Y <= header.Y {
				t.Fatalf("unexpected header %v or body %v", header, body)
			}
			footer, _ := tt.Find("Close")
			tt.Scroll(ui.Point{X: 319, Y: float32(tc.height / 2)}, 0, 100)
			tt.Advance(500 * time.Millisecond)
			if after, _ := tt.Find(paragraph); after == body {
				t.Fatal("body did not scroll")
			}
			if after, _ := tt.Find(tc.description); after != header {
				t.Fatal("header moved with the content")
			}
			if tc.name == "sticky-footer" {
				if after, ok := tt.Find("Close"); !ok || after != footer || after.Y < 350 || after.Y+after.H > 500 {
					t.Fatalf("footer not anchored: %v -> %v", footer, after)
				}
				click(t, tt, "Close")
				if tt.HasText(tc.description) {
					t.Fatal("sticky footer did not dismiss dialog")
				}
			}
		})
	}
}
