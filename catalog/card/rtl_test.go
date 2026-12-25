package card

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestArabicLogin(t *testing.T) {
	if arabicLogin != loginLocales["ar"] {
		t.Fatal("Arabic card copy differs from the direction locale")
	}
	ResetLocalizedLogin()
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, 638, 440)
	for _, text := range []string{arabicLogin.Title, arabicLogin.Description, arabicLogin.SignUp, arabicLogin.Email, arabicLogin.Password, arabicLogin.ForgotPassword, arabicLogin.Login, arabicLogin.LoginWithGoogle} {
		if !tt.HasText(text) {
			t.Errorf("missing Arabic text %q", text)
		}
	}
	if password, ok := tt.AccessByRole(ui.RoleTextField, arabicLogin.Password); !ok || !password.Password {
		t.Fatal("missing labeled password field")
	}
}
