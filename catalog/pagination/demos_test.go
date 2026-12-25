package pagination

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLLanguageSwitch(t *testing.T) {
	rtlLanguage.Set("Arabic (العربية)")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
	}, 800, 288)
	current := "Arabic (العربية)"
	for _, tc := range []struct {
		language, previous, first, next string
		rtl                             bool
	}{
		{"Arabic (العربية)", "السابق", "١", "التالي", true},
		{"English", "Previous", "1", "Next", false},
		{"Hebrew (עברית)", "הקודם", "1", "הבא", true},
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
		prev, ok := tt.Find(tc.previous)
		if !ok {
			t.Fatalf("%s: previous missing: %v", tc.language, tt.Texts())
		}
		first, ok := tt.Find(tc.first)
		if !ok {
			t.Fatalf("%s: first page missing", tc.language)
		}
		next, ok := tt.Find(tc.next)
		if !ok {
			t.Fatalf("%s: next missing", tc.language)
		}
		if (prev.X > first.X) != tc.rtl || (first.X > next.X) != tc.rtl {
			t.Errorf("%s: unexpected order: previous=%+v first=%+v next=%+v", tc.language, prev, first, next)
		}
	}
}

func TestDemoStepsResponsive(t *testing.T) {
	for _, build := range []struct {
		name string
		view func()
	}{
		{"demo", Demo},
		{"icons-only", IconsOnly},
		{"rtl", RTL},
	} {
		t.Run(build.name, func(t *testing.T) {
			rtlLanguage.Set("Arabic (العربية)")
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(build.view)
			}, 800, 320)
			text := "Previous"
			if build.name == "rtl" {
				text = "السابق"
			}
			for _, tc := range []struct {
				width float32
				show  bool
			}{{640, true}, {639, false}, {640, true}} {
				tt.Resize(tc.width, 320)
				if _, ok := tt.Find(text); ok != tc.show {
					t.Errorf("width %v: label %q visible=%v, want %v", tc.width, text, ok, tc.show)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Go to previous page"); !ok {
					t.Errorf("width %v: previous accessible name missing", tc.width)
				}
			}
		})
	}
}

func TestRowsPerPageSelection(t *testing.T) {
	rowsPerPage.Set("25")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(IconsOnly)
	}, 638, 320)
	if err := tt.Click("25"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("50"); err != nil {
		t.Fatal(err)
	}
	if rowsPerPage.Peek() != "50" {
		t.Fatalf("rows per page = %q", rowsPerPage.Peek())
	}
}
