package sidebar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T) *ui.Tester {
	t.Helper()
	collapsed, playground, models, docs, settings = false, true, false, false, false
	page, team, teamOpen, userOpen, projectOpen = "", 0, false, false, [3]bool{}
	view, ok := registry.Get("sidebar/demo")
	if !ok {
		t.Fatal("sidebar/demo is not registered")
	}
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		view(c)
	}, 700, 600)
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("click %q: %v; texts: %q", text, err, tt.Texts())
	}
	tt.Advance(200 * time.Millisecond)
}

func TestDemoNavigationAndFold(t *testing.T) {
	tt := preview(t)
	for _, text := range []string{"Acme Inc", "Platform", "History", "Projects", "Design Engineering", "shadcn"} {
		if !tt.HasText(text) {
			t.Errorf("missing %q", text)
		}
	}
	click(t, tt, "Playground")
	if playground || tt.HasText("History") {
		t.Fatal("Playground did not close")
	}
	click(t, tt, "Models")
	if !models || !tt.HasText("Genesis") {
		t.Fatal("Models did not open")
	}
	click(t, tt, "Genesis")
	if page != "Genesis" {
		t.Fatalf("page = %q", page)
	}
	click(t, tt, "Toggle sidebar")
	if !collapsed || tt.HasText("Projects") {
		t.Fatal("sidebar did not collapse to icons")
	}
	click(t, tt, "Toggle sidebar")
	if collapsed || !tt.HasText("Projects") {
		t.Fatal("sidebar did not expand")
	}
}

func TestDemoMenus(t *testing.T) {
	tt := preview(t)
	click(t, tt, "Acme Inc")
	if !tt.HasText("Acme Corp.") {
		t.Fatalf("team menu not open: %q", tt.Texts())
	}
	click(t, tt, "Acme Corp.")
	if team != 1 || teamOpen || !tt.HasText("Startup") {
		t.Fatal("team selection failed")
	}
	click(t, tt, "shadcn")
	if !tt.HasText("Notifications") {
		t.Fatalf("account menu not open: %q", tt.Texts())
	}
	click(t, tt, "Notifications")
	if page != "Notifications" || userOpen {
		t.Fatal("account menu selection failed")
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "More Design Engineering")
	if !ok {
		t.Fatal("project action is missing")
	}
	b := action.Bounds
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("View Project") {
		t.Fatalf("project menu not open: %q", tt.Texts())
	}
	click(t, tt, "Share Project")
	if page != "Design Engineering" || projectOpen[0] {
		t.Fatal("project menu selection failed")
	}
}
