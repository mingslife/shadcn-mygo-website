package table

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLLanguageSelection(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, 638, 480)
	for _, text := range []string{"الفاتورة", "قائمة بفواتيرك الأخيرة."} {
		if !tt.HasText(text) {
			t.Fatalf("missing Arabic text %q: %q", text, tt.Texts())
		}
	}
	for _, tc := range []struct{ current, next, expected string }{
		{"Arabic (العربية)", "English", "A list of your recent invoices."},
		{"English", "Hebrew (עברית)", "רשימת החשבוניות האחרונות שלך."},
	} {
		for _, label := range []string{tc.current, tc.next} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(100 * time.Millisecond)
		}
		if !tt.HasText(tc.expected) {
			t.Fatalf("missing %q: %q", tc.expected, tt.Texts())
		}
	}
}
