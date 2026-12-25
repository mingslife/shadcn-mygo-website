package togglegroup

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestOutlineSingleSelectionCanBeCleared(t *testing.T) {
	outlineSel.Set("all")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(Outline)
	}, 320, 200)
	for _, step := range []struct {
		label, want string
	}{
		{"All", ""},
		{"Missed", "missed"},
		{"All", "all"},
		{"All", ""},
	} {
		if err := tt.Click(step.label); err != nil {
			t.Fatal(err)
		}
		if got := outlineSel.Peek(); got != step.want {
			t.Fatalf("after clicking %s: got %q, want %q", step.label, got, step.want)
		}
	}
}

func TestRTLLanguagesDirectionAndSelection(t *testing.T) {
	rtlSel.Set("list")
	t.Cleanup(func() { rtlSel.Set("list") })
	tt := ui.NewTester(func() { theme.Apply(); RTL() }, 638, 352)
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Language"); !ok {
		t.Fatal("language selector has no accessible name")
	}
	checkOrder := func(first, last string, rtl bool) {
		t.Helper()
		a, aOK := tt.Find(first)
		b, bOK := tt.Find(last)
		if !aOK || !bOK || (rtl && a.X <= b.X) || (!rtl && a.X >= b.X) {
			t.Fatalf("wrong order for %q and %q: %+v %+v", first, last, a, b)
		}
	}
	checkOrder("قائمة", "بطاقات", true)
	if err := tt.Click("شبكة"); err != nil {
		t.Fatal(err)
	}
	if rtlSel.Peek() != "grid" {
		t.Fatalf("selection = %q, want grid", rtlSel.Peek())
	}
	for _, step := range []struct {
		current, next, first, last string
		rtl                        bool
	}{
		{"Arabic (العربية)", "English", "List", "Cards", false},
		{"English", "Hebrew (עברית)", "רשימה", "כרטיסים", true},
		{"Hebrew (עברית)", "Arabic (العربية)", "قائمة", "بطاقات", true},
	} {
		for _, name := range []string{step.current, step.next} {
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
		}
		checkOrder(step.first, step.last, step.rtl)
		if rtlSel.Peek() != "grid" {
			t.Fatalf("%s: selection lost: %q", step.next, rtlSel.Peek())
		}
	}
	if err := tt.Click("Translation notice"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.") {
		t.Fatal("translation notice missing")
	}
}
