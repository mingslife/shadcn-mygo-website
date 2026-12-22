package textarea

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("textarea/" + name)
	if !ok {
		t.Fatalf("textarea/%s not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		if name == "rtl" {
			view()
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
		}
	}, float32(width), float32(320))
}

func TestExamplesFitAndCenter(t *testing.T) {
	for _, name := range []string{"demo", "field", "disabled", "invalid", "button", "rtl"} {
		for _, width := range []int{240, 320, 638} {
			t.Run(fmt.Sprintf("%s/%d", name, width), func(t *testing.T) {
				tt := preview(t, name, width)
				info, ok := tt.AccessByRole(ui.RoleTextField, "")
				if !ok || (name != "disabled" && !info.Multiline) || info.Bounds.W <= 0 ||
					info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width) {
					t.Fatalf("textarea outside preview: %+v", info)
				}
				if center := info.Bounds.X + info.Bounds.W/2; center < float32(width)/2-1 || center > float32(width)/2+1 {
					t.Fatalf("textarea not centered: %+v", info.Bounds)
				}
			})
		}
	}
}

func TestFieldAndValidation(t *testing.T) {
	tt := preview(t, "field", 638)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Message")
	if !ok || info.Description != "Enter your message below." {
		t.Fatalf("field name or description missing: %+v", info)
	}
	desc, ok := tt.Find("Enter your message below.")
	if !ok || desc.Y+desc.H > info.Bounds.Y {
		t.Fatalf("description should precede the textarea: %+v, %+v", desc, info.Bounds)
	}
	if err := tt.Click("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	info, _ = tt.AccessByRole(ui.RoleTextField, "Message")
	if info.Value != "hello" {
		t.Fatalf("label did not focus the textarea: %+v", info)
	}

	tt = preview(t, "disabled", 638)
	info, ok = tt.AccessByRole(ui.RoleTextField, "Message")
	if !ok || !info.Disabled {
		t.Fatalf("disabled textarea missing: %+v", info)
	}
	tt = preview(t, "invalid", 638)
	info, ok = tt.AccessByRole(ui.RoleTextField, "Message")
	if !ok || !info.Invalid || info.Description != "Please enter a valid message." {
		t.Fatalf("invalid state or error missing: %+v", info)
	}
}

func TestButtonAndRTLLanguages(t *testing.T) {
	tt := preview(t, "button", 638)
	button, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	field, _ := tt.AccessByRole(ui.RoleTextField, "")
	if !ok || button.Bounds.X != field.Bounds.X || button.Bounds.W != field.Bounds.W {
		t.Fatalf("button does not fill the field width: %+v, %+v", button, field)
	}

	tt = preview(t, "rtl", 638)
	assertAlignment := func(label string, rtl bool) {
		t.Helper()
		field, ok := tt.AccessByRole(ui.RoleTextField, label)
		text, found := tt.Find(label)
		if !ok || !found {
			t.Fatalf("RTL field or label %q missing", label)
		}
		if rtl && (text.X+text.W < field.Bounds.X+field.Bounds.W-2 || text.X+text.W > field.Bounds.X+field.Bounds.W+2) ||
			!rtl && (text.X < field.Bounds.X-2 || text.X > field.Bounds.X+2) {
			t.Fatalf("label %q not aligned to field: label=%+v field=%+v", label, text, field.Bounds)
		}
	}
	assertAlignment("التعليقات", true)
	for _, tc := range []struct{ current, next, label string }{
		{"Arabic (العربية)", "English", "Feedback"},
		{"English", "Hebrew (עברית)", "משוב"},
		{"Hebrew (עברית)", "Arabic (العربية)", "التعليقات"},
	} {
		if err := tt.Click(tc.current); err != nil {
			t.Fatal(err)
		}
		tt.Advance(100 * time.Millisecond)
		if err := tt.Click(tc.next); err != nil {
			t.Fatal(err)
		}
		tt.Advance(100 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTextField, tc.label); !ok {
			t.Fatalf("language %q missing textarea label: %q", tc.next, tt.Texts())
		}
		assertAlignment(tc.label, tc.next != "English")
	}
}
