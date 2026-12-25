package separator

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestMenuResponsive(t *testing.T) {
	for _, width := range []int{320, 638, 800} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(Menu)
			}, float32(width), 288)
			if _, ok := tt.Find("Help"); ok != (width >= 768) {
				t.Fatalf("Help visibility incorrect at width %d", width)
			}
			if _, ok := tt.Find("Account"); !ok {
				t.Fatal("Account missing")
			}
		})
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		Menu()
	}, 767, 288)
	tt.Resize(768, 288)
	if _, ok := tt.Find("Help"); !ok {
		t.Fatal("Help did not appear at the breakpoint")
	}
	tt.Resize(767, 288)
	if _, ok := tt.Find("Help"); ok {
		t.Fatal("Help remained visible below the breakpoint")
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, 638, 288)
	choices := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	subtitles := []string{
		"The Foundation for your Design System",
		"الأساس لنظام التصميم الخاص بك",
		"הבסיס למערכת העיצוב שלך",
	}
	current := 1
	for _, next := range []int{1, 0, 2, 1} {
		if current != next {
			for _, label := range []string{choices[current], choices[next]} {
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
		}
		current = next
		if _, ok := tt.Find(subtitles[next]); !ok {
			t.Fatalf("%s subtitle missing: %q", choices[next], tt.Texts())
		}
	}
}

func TestRTLTranslationNotice(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, 638, 288)
	const english = "I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors."
	if _, ok := tt.Find(english); ok {
		t.Fatal("notice should initially be closed")
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		english,
		"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
		"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
	} {
		if _, ok := tt.Find(text); !ok {
			t.Errorf("notice text missing: %q", text)
		}
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find(english); ok {
		t.Fatal("notice should close when toggled again")
	}
}
