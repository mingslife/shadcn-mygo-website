package sheet

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("sheet/" + name)
	if !ok {
		t.Fatalf("missing sheet/%s", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		container := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		if name != "rtl" {
			container.Style(s.Align(s.Center), s.Justify(s.Center)).Style(s.Padding(20))
		}
		container.Children(func() { view() })
	}, float32(width), float32(height))
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
}

func TestProfile(t *testing.T) {
	tt := preview(t, "demo", 638, 380)
	click(t, tt, "Open")
	name, ok := tt.AccessByRole(ui.RoleTextField, "Name")
	if !ok || name.Value != "Pedro Duarte" {
		t.Fatalf("unexpected name: %+v", name)
	}
	username, ok := tt.AccessByRole(ui.RoleTextField, "Username")
	if !ok || username.Value != "@peduarte" {
		t.Fatalf("unexpected username: %+v", username)
	}
	edit := func(value string) {
		t.Helper()
		field, _ := tt.AccessByRole(ui.RoleTextField, "Name")
		tt.ClickAt(ui.Point{X: field.Bounds.X + 12, Y: field.Bounds.Y + 12})
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(value)
	}
	edit("Alice")
	click(t, tt, "Close")
	click(t, tt, "Open")
	name, _ = tt.AccessByRole(ui.RoleTextField, "Name")
	if name.Value != "Pedro Duarte" {
		t.Fatalf("close persisted unsaved name: %q", name.Value)
	}
	edit("Alice")
	click(t, tt, "Save changes")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Fatal("save unexpectedly dismissed sheet")
	}
	name, _ = tt.AccessByRole(ui.RoleTextField, "Name")
	if name.Value != "Alice" {
		t.Fatalf("save changed the input: %q", name.Value)
	}
	click(t, tt, "Close")
	click(t, tt, "Open")
	name, _ = tt.AccessByRole(ui.RoleTextField, "Name")
	if name.Value != "Pedro Duarte" {
		t.Fatalf("reopened sheet retained edited name: %q", name.Value)
	}
}

func TestSides(t *testing.T) {
	for _, side := range []string{"Top", "Right", "Bottom", "Left"} {
		t.Run(side, func(t *testing.T) {
			tt := preview(t, "side", 638, 600)
			click(t, tt, side)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile")
			if !ok {
				t.Fatal("panel not open")
			}
			b := panel.Bounds
			switch side {
			case "Top":
				if b.Y != 0 || b.H > 300 || b.W != 638 {
					t.Fatalf("top bounds: %+v", b)
				}
			case "Bottom":
				if b.Y+b.H != 600 || b.H > 300 || b.W != 638 {
					t.Fatalf("bottom bounds: %+v", b)
				}
			case "Left":
				if b.X != 0 || b.H != 600 {
					t.Fatalf("left bounds: %+v", b)
				}
			case "Right":
				if b.X+b.W != 638 || b.H != 600 {
					t.Fatalf("right bounds: %+v", b)
				}
			}
			body, ok := tt.Find(paragraph)
			cancel, found := tt.Find("Cancel")
			if !ok || !found || cancel.Y+cancel.H > 600 || cancel.Y < b.Y {
				t.Fatalf("body or footer not visible: body=%v cancel=%v panel=%v", body, cancel, b)
			}
			tt.Scroll(ui.Point{X: b.X + b.W/2, Y: body.Y + 10}, 0, 100)
			tt.Advance(500 * time.Millisecond)
			if after, _ := tt.Find(paragraph); after == body {
				t.Fatal("body did not scroll")
			}
			if after, _ := tt.Find("Cancel"); after != cancel {
				t.Fatal("footer moved while scrolling")
			}
			click(t, tt, "Save changes")
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
				t.Fatal("save unexpectedly dismissed sheet")
			}
			click(t, tt, "Cancel")
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); ok {
				t.Fatal("cancel did not dismiss sheet")
			}
		})
	}
}

func TestNoCloseButton(t *testing.T) {
	tt := preview(t, "no-close-button", 638, 400)
	click(t, tt, "Open Sheet")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "No Close Button"); !ok {
		t.Fatal("sheet not open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("unexpected close button")
	}
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "No Close Button"); ok {
		t.Fatal("backdrop did not dismiss sheet")
	}
}

func TestSidePreviewSpacing(t *testing.T) {
	for _, side := range []string{"Top", "Bottom"} {
		t.Run(side, func(t *testing.T) {
			tt := preview(t, "side", 638, 600)
			click(t, tt, side)
			panel, _ := tt.AccessByRole(ui.RoleDialog, "Edit profile")
			description, ok := tt.Find(english.description)
			if !ok || description.X-panel.Bounds.X != 16 || description.Y-panel.Bounds.Y < 16 {
				t.Fatalf("unexpected header padding: panel=%+v description=%+v", panel.Bounds, description)
			}
			cancelButton, ok := tt.AccessByRole(ui.RoleButton, "Cancel")
			cancel := cancelButton.Bounds
			if !ok || cancel.Y < panel.Bounds.Y || cancel.Y+cancel.H > panel.Bounds.Y+panel.Bounds.H {
				t.Fatalf("footer outside panel: panel=%+v cancel=%+v", panel.Bounds, cancel)
			}
			if cancel.X-panel.Bounds.X != 16 || panel.Bounds.Y+panel.Bounds.H-(cancel.Y+cancel.H) < 16 || panel.Bounds.Y+panel.Bounds.H-(cancel.Y+cancel.H) > 17 {
				t.Fatalf("unexpected footer padding: panel=%+v cancel=%+v", panel.Bounds, cancel)
			}
			saveButton, ok := tt.AccessByRole(ui.RoleButton, "Save changes")
			save := saveButton.Bounds
			if !ok || cancel.Y-(save.Y+save.H) != 8 {
				t.Fatalf("unexpected footer gap: save=%+v cancel=%+v", save, cancel)
			}
			body, ok := tt.Find(paragraph)
			if !ok || body.Y+10 >= cancel.Y {
				t.Fatalf("body has no visible scrolling area: body=%+v cancel=%+v", body, cancel)
			}
			tt.Scroll(ui.Point{X: 319, Y: body.Y + 5}, 0, 100)
			tt.Advance(300 * time.Millisecond)
			if after, _ := tt.Find(paragraph); after == body {
				t.Fatal("body did not scroll in side preview")
			}
		})
	}
}

func TestRTL(t *testing.T) {
	tt := preview(t, "rtl", 638, 380)
	click(t, tt, "فتح")
	panel, ok := tt.AccessByRole(ui.RoleDialog, "تعديل الملف الشخصي")
	if !ok || panel.Bounds.X != 0 {
		t.Fatalf("expected left sheet: %+v", panel)
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "الاسم"); !ok {
		t.Fatal("missing translated input")
	}
	click(t, tt, "حفظ التغييرات")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "تعديل الملف الشخصي"); !ok {
		t.Fatal("save unexpectedly dismissed RTL sheet")
	}
	click(t, tt, "إغلاق")
	click(t, tt, "Arabic (العربية)")
	click(t, tt, "English")
	click(t, tt, "Open")
	panel, ok = tt.AccessByRole(ui.RoleDialog, "Edit profile")
	if !ok || panel.Bounds.X+panel.Bounds.W != 638 {
		t.Fatalf("expected right English sheet: %+v", panel)
	}
	click(t, tt, "Close")
	click(t, tt, "English")
	click(t, tt, "Hebrew (עברית)")
	click(t, tt, "פתח")
	panel, ok = tt.AccessByRole(ui.RoleDialog, "עריכת פרופיל")
	if !ok || panel.Bounds.X != 0 {
		t.Fatalf("expected left Hebrew sheet: %+v", panel)
	}
}
