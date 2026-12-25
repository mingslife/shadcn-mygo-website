package label

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/field"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelsNameAndToggleCheckbox(t *testing.T) {
	rtlLanguage.Set("Arabic (العربية)")
	for _, tc := range []struct {
		name, text string
		build      func()
		checked    *ui.Signal[bool]
		rtl        bool
	}{
		{"demo", "Accept terms and conditions", Demo, accept, false},
		{"rtl", "قبول الشروط والأحكام", RTL, rtlAccept, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.checked.Set(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(tc.build)
			}, 638, 140)
			box, ok := tt.AccessByRole(ui.RoleCheckBox, tc.text)
			if !ok {
				t.Fatalf("checkbox is not named by %q", tc.text)
			}
			label, ok := tt.Find(tc.text)
			if !ok {
				t.Fatalf("label %q not found", tc.text)
			}
			if tc.rtl && box.Bounds.X <= label.X || !tc.rtl && box.Bounds.X >= label.X {
				t.Errorf("incorrect visual order: checkbox=%+v label=%+v", box.Bounds, label)
			}
			if err := tt.Click(tc.text); err != nil {
				t.Fatal(err)
			}
			if !tc.checked.Peek() {
				t.Fatal("clicking label did not toggle checkbox")
			}
		})
	}
}

func TestFieldPreviewFitsOfficialHeight(t *testing.T) {
	for _, viewport := range []struct{ width, height float32 }{{320, 850}, {638, 704}} {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(field.Demo)
		}, viewport.width, viewport.height)
		for _, text := range []string{"Payment Method", "Submit", "Cancel"} {
			bounds, ok := tt.Find(text)
			if !ok || bounds.Y < 0 || bounds.Y+bounds.H > viewport.height {
				t.Errorf("width %v: %s outside %vpx preview: %+v", viewport.width, text, viewport.height, bounds)
			}
		}
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	for _, width := range []int{320, 638} {
		rtlLanguage.Set("Arabic (العربية)")
		rtlAccept.Set(false)
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
		}, float32(width), 288)
		current := "Arabic (العربية)"
		for _, tc := range []struct {
			language, text string
			rtl            bool
		}{
			{"Arabic (العربية)", "قبول الشروط والأحكام", true},
			{"English", "Accept terms and conditions", false},
			{"Hebrew (עברית)", "קבל תנאים והגבלות", true},
			{"Arabic (العربية)", "قبول الشروط والأحكام", true},
		} {
			if current != tc.language {
				if err := tt.Click(current); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click(tc.language); err != nil {
					t.Fatal(err)
				}
			}
			current = tc.language
			box, ok := tt.AccessByRole(ui.RoleCheckBox, tc.text)
			if !ok {
				t.Fatalf("%d: checkbox missing accessible name %q; texts: %v", width, tc.text, tt.Texts())
			}
			label, ok := tt.Find(tc.text)
			if !ok || (box.Bounds.X > label.X) != tc.rtl {
				t.Fatalf("%d: incorrect %s order: checkbox=%+v label=%+v", width, tc.language, box.Bounds, label)
			}
			if box.Bounds.Y < 64 || box.Bounds.Y+box.Bounds.H > 288 || box.Bounds.W <= 0 || box.Bounds.H <= 0 {
				t.Fatalf("%d: checkbox outside preview: %+v", width, box.Bounds)
			}
			before := rtlAccept.Peek()
			if err := tt.Click(tc.text); err != nil {
				t.Fatal(err)
			}
			if rtlAccept.Peek() == before {
				t.Fatalf("%s: label did not toggle checkbox", tc.language)
			}
		}
	}
}
