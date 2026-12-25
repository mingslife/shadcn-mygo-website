package spinner

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestResponsiveExamples(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func()
		role ui.AccessRole
	}{
		{"demo", Demo, ui.RoleStatus},
		{"input-group", InputGroup, ui.RoleTextField},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(tc.view)
			}, 638, 320)
			var wide float32
			for _, width := range []float32{638, 320, 638} {
				tt.Resize(width, 320)
				control, ok := tt.AccessByRole(tc.role, "")
				if !ok || control.Bounds.X < 20 || control.Bounds.X+control.Bounds.W > width-20 {
					t.Fatalf("width %v: control outside preview: %+v (found %v)", width, control.Bounds, ok)
				}
				if tc.name == "input-group" {
					if width == 638 {
						if wide != 0 && control.Bounds.W != wide {
							t.Fatalf("input did not restore its width: %v != %v", control.Bounds.W, wide)
						}
						wide = control.Bounds.W
					} else if control.Bounds.W >= wide {
						t.Fatalf("input did not shrink: %v >= %v", control.Bounds.W, wide)
					}
				}
			}
		})
	}
}

func TestRTLTranslationNotice(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, 638, 288)
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	for _, note := range []string{
		"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
		"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
		"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
	} {
		if _, ok := tt.Find(note); !ok {
			t.Errorf("translation notice missing %q", note)
		}
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	for _, width := range []float32{320, 638} {
		tt := ui.NewTester(func() {
			theme.Apply()
			RTL()
		}, width, 288)
		current := "Arabic (العربية)"
		for _, tc := range []struct {
			language, title, amount string
			rtl                     bool
		}{
			{"Arabic (العربية)", "جاري معالجة الدفع...", "١٠٠.٠٠ دولار", true},
			{"English", "Processing payment...", "$100.00", false},
			{"Hebrew (עברית)", "מעבד תשלום...", "$100.00", true},
			{"Arabic (العربية)", "جاري معالجة الدفع...", "١٠٠.٠٠ دولار", true},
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
			title, titleOK := tt.Find(tc.title)
			amount, amountOK := tt.Find(tc.amount)
			indicator, indicatorOK := tt.AccessByRole(ui.RoleStatus, "Loading")
			if !titleOK || !amountOK || !indicatorOK {
				t.Fatalf("%s: missing title, amount or indicator: %q", tc.language, tt.Texts())
			}
			if (indicator.Bounds.X > amount.X) != tc.rtl || title.X < 20 || title.X+title.W > width-20 || amount.X < 20 || amount.X+amount.W > width-20 {
				t.Fatalf("width %v, %s: indicator=%+v title=%+v amount=%+v", width, tc.language, indicator.Bounds, title, amount)
			}
		}
	}
}
