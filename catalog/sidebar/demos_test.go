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
	resetDemo()
	view, ok := registry.Get("sidebar/demo")
	if !ok {
		t.Fatal("sidebar/demo is not registered")
	}
	return ui.NewTester(func() {
		theme.Apply()
		view()
	}, float32(800), float32(600))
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
	if playground.Get() || tt.HasText("History") {
		t.Fatal("Playground did not close")
	}
	click(t, tt, "Models")
	if !models.Get() || !tt.HasText("Genesis") {
		t.Fatal("Models did not open")
	}
	click(t, tt, "Genesis")
	if page.Get() != "Genesis" {
		t.Fatalf("page.Get() = %q", page.Get())
	}
	click(t, tt, "Toggle sidebar")
	if !collapsed.Get() || tt.HasText("Projects") {
		t.Fatal("sidebar did not collapse to icons")
	}
	click(t, tt, "Toggle sidebar")
	if collapsed.Get() || !tt.HasText("Projects") {
		t.Fatal("sidebar did not expand")
	}
}

func TestDemoMenus(t *testing.T) {
	tt := preview(t)
	click(t, tt, "Acme Inc")
	if !tt.HasText("Acme Corp.") {
		t.Fatalf("team.Get() menu not open: %q", tt.Texts())
	}
	trigger, _ := tt.AccessByRole(ui.RoleButton, "Switch team")
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok || menu.Bounds.X < trigger.Bounds.X+trigger.Bounds.W {
		t.Fatalf("desktop team menu should open to the right: trigger=%+v menu=%+v", trigger.Bounds, menu.Bounds)
	}
	click(t, tt, "Acme Corp.")
	if team.Get() != 1 || teamOpen.Get() || !tt.HasText("Startup") {
		t.Fatal("team.Get() selection failed")
	}
	click(t, tt, "shadcn")
	if !tt.HasText("Notifications") {
		t.Fatalf("account menu not open: %q", tt.Texts())
	}
	click(t, tt, "Notifications")
	if page.Get() != "Notifications" || userOpen.Get() {
		t.Fatal("account menu selection failed")
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "More Design Engineering")
	if !ok {
		t.Fatal("project action is missing")
	}
	b := action.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("View Project") {
		t.Fatalf("project menu not open: %q", tt.Texts())
	}
	click(t, tt, "Share Project")
	if page.Get() != "Design Engineering" || projectOpen[0].Get() {
		t.Fatal("project menu selection failed")
	}
}

func TestProjectActionAppearsOnHover(t *testing.T) {
	tt := preview(t)
	action, ok := tt.AccessByRole(ui.RoleButton, "More Design Engineering")
	if !ok {
		t.Fatal("missing project action")
	}
	before := tt.Image()
	b := action.Bounds
	pixels := make([][4]uint32, 0)
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			r, g, bl, a := before.At(x, y).RGBA()
			pixels = append(pixels, [4]uint32{r, g, bl, a})
		}
	}
	row, ok := tt.Find("Design Engineering")
	if !ok {
		t.Fatal("missing project row")
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	after := tt.Image()
	i, changed := 0, false
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			r, g, bl, a := after.At(x, y).RGBA()
			if pixels[i] != [4]uint32{r, g, bl, a} {
				changed = true
			}
			i++
		}
	}
	if !changed {
		t.Fatal("project action did not appear when its row was hovered")
	}
}
