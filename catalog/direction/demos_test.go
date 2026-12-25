package direction

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/card"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLanguageSwitch(t *testing.T) {
	view, ok := registry.Get("direction/demo")
	if !ok {
		t.Fatal("direction demo is not registered")
	}
	for _, width := range []int{638, 320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				view()
			}, float32(width), float32(460))
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			current := card.Locale("ar")
			for i, lang := range []string{"ar", "en", "he", "ar"} {
				next := card.Locale(lang)
				if i > 0 {
					click(current.Label)
					click(next.Label)
				}
				current = next
				title, titleOK := tt.Find(current.Title)
				signUp, signUpOK := tt.Find(current.SignUp)
				label, labelOK := tt.Find(current.Password)
				forgot, forgotOK := tt.Find(current.ForgotPassword)
				if !titleOK || !signUpOK || !labelOK || !forgotOK {
					t.Fatalf("%s: incomplete card, have %q", lang, tt.Texts())
				}
				if rtl := current.Dir == "rtl"; (title.X > signUp.X) != rtl || (label.X > forgot.X) != rtl {
					t.Fatalf("%s: layout did not mirror the header and password row", lang)
				}
				password, ok := tt.AccessByRole(ui.RoleTextField, current.Password)
				if !ok || !password.Password {
					t.Fatalf("%s: missing labeled password field", lang)
				}
				email, ok := tt.AccessByRole(ui.RoleTextField, current.Email)
				if !ok || title.Y < 64 || email.Bounds.X < 20 || email.Bounds.X+email.Bounds.W > float32(width)-20 {
					t.Fatalf("%s: card does not fit the preview", lang)
				}
				if i == 0 {
					tt.ClickAt(ui.Point{X: email.Bounds.X + 10, Y: email.Bounds.Y + 12})
					tt.Type("m@example.com")
				} else if email.Value != "m@example.com" {
					t.Fatalf("%s: switching language lost the email (%q)", lang, email.Value)
				}
			}
		})
	}
}
