package skeleton

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLLanguageSwitch(t *testing.T) {
	rtlLanguage.Set(rtlLanguages[1])
	t.Cleanup(func() { rtlLanguage.Set(rtlLanguages[1]) })
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
	}, 638, 352)
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Language"); !ok {
		t.Fatal("language selector has no accessible name")
	}
	for _, tc := range []struct {
		language string
		rtl      bool
	}{
		{rtlLanguages[1], true},
		{rtlLanguages[0], false},
		{rtlLanguages[2], true},
		{rtlLanguages[1], true},
	} {
		if rtlLanguage.Get() != tc.language {
			if err := tt.Click("Language"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleListItem, tc.language); !ok {
				t.Fatalf("language option %q is inaccessible", tc.language)
			}
			if err := tt.Click(tc.language); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
		}
		if rtlLanguage.Get() != tc.language {
			t.Fatalf("language = %q, want %q", rtlLanguage.Get(), tc.language)
		}
		// At the vertical center of the hero, only the circle is painted.
		img := tt.Image()
		left, right := img.RGBAAt(186, 208).R, img.RGBAAt(452, 208).R
		if tc.rtl && right >= left || !tc.rtl && left >= right {
			t.Fatalf("%s: wrong circle direction: left=%d right=%d", tc.language, left, right)
		}
	}
}

func TestRTLTranslationNotice(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
	}, 638, 352)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Toggle"); !ok {
		t.Fatal("translation notice button has no accessible name")
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
		"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
		"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
	} {
		if _, ok := tt.Find(text); !ok {
			t.Errorf("translation notice missing %q", text)
		}
	}
}
