package menubar

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesOpenExpectedMenus(t *testing.T) {
	for _, tc := range []struct {
		name, trigger, item string
		build               func()
		open                *ui.Signal[bool]
		height              float32
	}{
		{"demo", "File", "New Tab", Demo, dFile, 420},
		{"checkbox", "View", "Always Show Full URLs", Checkbox, cView, 340},
		{"radio", "Profiles", "Benoit", Radio, rProfiles, 340},
		{"submenu", "File", "Share", Submenu, sFile, 380},
		{"icons", "File", "New File", Icons, iFile, 320},
		{"rtl", "ملف", "علامة تبويب جديدة", RTL, tFile, 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.open.Set(false)
			t.Cleanup(func() { tc.open.Set(false) })
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(tc.build)
			}, 638, tc.height)
			if err := tt.Click(tc.trigger); err != nil {
				t.Fatal(err)
			}
			if !tc.open.Peek() || !tt.HasText(tc.item) {
				t.Fatalf("menu %q did not show %q", tc.trigger, tc.item)
			}
		})
	}
}

func TestCheckboxAndRadioSelections(t *testing.T) {
	cView.Set(false)
	cURLs.Set(true)
	rProfiles.Set(false)
	rUser.Set("Benoit")
	t.Cleanup(func() {
		cView.Set(false)
		cURLs.Set(true)
		rProfiles.Set(false)
		rUser.Set("Benoit")
	})
	for _, tc := range []struct {
		build         func()
		trigger, item string
		check         func() bool
	}{
		{Checkbox, "View", "Always Show Full URLs", func() bool { return !cURLs.Peek() }},
		{Radio, "Profiles", "Andy", func() bool { return rUser.Peek() == "Andy" && !rProfiles.Peek() }},
	} {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(tc.build)
		}, 638, 340)
		if err := tt.Click(tc.trigger); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click(tc.item); err != nil {
			t.Fatal(err)
		}
		if !tc.check() {
			t.Errorf("selection %q did not update state", tc.item)
		}
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	for _, width := range []float32{320, 360, 638} {
		t.Run(fmt.Sprintf("width-%g", width), func(t *testing.T) {
			tLanguage.Set("Arabic (العربية)")
			tFile.Set(false)
			tView.Set(false)
			tProfiles.Set(false)
			tFullURLs.Set(true)
			tProfile.Set("Benoit")
			t.Cleanup(func() {
				tLanguage.Set("Arabic (العربية)")
				tFile.Set(false)
				tView.Set(false)
				tProfiles.Set(false)
				tFullURLs.Set(true)
				tProfile.Set("Benoit")
			})
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(RTL)
			}, width, 420)
			current := "Arabic (العربية)"
			for i, tc := range []struct {
				language, file, edit, newTab, view, urls, profiles string
				share, email                                       string
				rtl                                                bool
			}{
				{"Arabic (العربية)", "ملف", "تعديل", "علامة تبويب جديدة", "عرض", "عناوين URL الكاملة", "الملفات الشخصية", "مشاركة", "رابط البريد الإلكتروني", true},
				{"English", "File", "Edit", "New Tab", "View", "Full URLs", "Profiles", "Share", "Email link", false},
				{"Hebrew (עברית)", "קובץ", "ערוך", "כרטיסייה חדשה", "תצוגה", "כתובות URL מלאות", "פרופילים", "שתף", "קישור אימייל", true},
				{"Arabic (العربية)", "ملف", "تعديل", "علامة تبويب جديدة", "عرض", "عناوين URL الكاملة", "الملفات الشخصية", "مشاركة", "رابط البريد الإلكتروني", true},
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
				file, ok := tt.Find(tc.file)
				if !ok {
					t.Fatalf("%s: missing File trigger: %v", current, tt.Texts())
				}
				edit, ok := tt.Find(tc.edit)
				if !ok || (file.X > edit.X) != tc.rtl {
					t.Fatalf("%s: incorrect direction: File=%+v Edit=%+v", current, file, edit)
				}
				if file.Y < 84 || file.Y+file.H > 400 {
					t.Fatalf("%s: trigger outside preview: %+v", current, file)
				}
				if err := tt.Click(tc.file); err != nil {
					t.Fatal(err)
				}
				if !tt.HasText(tc.newTab) {
					t.Fatalf("%s: missing translated menu item", current)
				}
				if err := tt.Click(tc.newTab); err != nil {
					t.Fatal(err)
				}
				if width == 638 {
					if err := tt.Click(tc.file); err != nil {
						t.Fatal(err)
					}
					share, ok := tt.Find(tc.share)
					if !ok {
						t.Fatalf("%s: submenu trigger missing", current)
					}
					tt.MoveTo(ui.Point{X: share.X + share.W/2, Y: share.Y + share.H/2})
					tt.Frame()
					email, found := tt.Find(tc.email)
					if !found || (email.X < share.X) != tc.rtl {
						t.Fatalf("%s: submenu direction or translation incorrect: share=%+v email=%+v", current, share, email)
					}
					if err := tt.Click(tc.email); err != nil {
						t.Fatal(err)
					}
				}
				if i == 0 {
					if err := tt.Click(tc.view); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click(tc.urls); err != nil {
						t.Fatal(err)
					}
					tView.Set(false)
					tt.Frame()
					if err := tt.Click(tc.profiles); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click("Andy"); err != nil {
						t.Fatal(err)
					}
				}
				if tFullURLs.Peek() || tProfile.Peek() != "Andy" {
					t.Fatalf("%s: selections changed during language switch", current)
				}
			}
		})
	}
}
