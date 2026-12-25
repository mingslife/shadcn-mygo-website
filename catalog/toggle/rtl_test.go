package toggle

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLLanguagesAndBookmarkState(t *testing.T) {
	rtlBookmark.Set(false)
	t.Cleanup(func() { rtlBookmark.Set(false) })
	tt := ui.NewTester(func() { theme.Apply(); RTL() }, 638, 352)
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Language"); !ok {
		t.Fatal("language selector has no accessible name")
	}
	if !tt.HasText("إشارة مرجعية") {
		t.Fatalf("missing Arabic bookmark: %q", tt.Texts())
	}
	checkDirection := func(label string, rtl bool) {
		t.Helper()
		text, ok := tt.Find(label)
		if !ok || (rtl && text.X+text.W/2 >= 319) || (!rtl && text.X+text.W/2 <= 319) {
			t.Fatalf("%s: text is on the wrong side of the centered icon: %+v", label, text)
		}
	}
	checkDirection("إشارة مرجعية", true)
	if err := tt.Click("Toggle bookmark"); err != nil {
		t.Fatal(err)
	}
	if !rtlBookmark.Peek() {
		t.Fatal("bookmark did not toggle")
	}
	for _, step := range []struct {
		current, next, label string
		rtl                  bool
	}{
		{"Arabic (العربية)", "English", "Bookmark", false},
		{"English", "Hebrew (עברית)", "סימנייה", true},
		{"Hebrew (עברית)", "Arabic (العربية)", "إشارة مرجعية", true},
	} {
		for _, name := range []string{step.current, step.next} {
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
		}
		if !tt.HasText(step.label) || !rtlBookmark.Peek() {
			t.Fatalf("%s: label or pressed state lost: %q", step.next, tt.Texts())
		}
		checkDirection(step.label, step.rtl)
	}
	if err := tt.Click("Translation notice"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.") {
		t.Fatal("translation notice missing")
	}
}
