package empty

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("empty/" + name)
	if !ok {
		t.Fatalf("example %q is not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { view() })
	}, float32(width), float32(height))
}

func TestExamplesFitPreview(t *testing.T) {
	for _, example := range []struct {
		name string
		text []string
	}{
		{"demo", []string{"No Projects Yet", "Create Project", "Import Project", "Learn More"}},
		{"outline", []string{"Cloud Storage Empty", "Upload Files"}},
		{"background", []string{"No Notifications", "Refresh"}},
		{"avatar", []string{"User Offline", "Leave Message"}},
		{"avatar-group", []string{"No Team Members", "Invite Members"}},
		{"input-group", []string{"404 - Not Found", "Need help?", "Contact support"}},
	} {
		for _, width := range []int{638, 320} {
			t.Run(fmt.Sprintf("%s/%d", example.name, width), func(t *testing.T) {
				tt := tester(t, example.name, width, 384)
				for _, text := range example.text {
					r, ok := tt.Find(text)
					if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(width) || r.Y < 0 || r.Y+r.H > 384 {
						t.Errorf("%q missing or outside the preview: %+v", text, r)
					}
				}
			})
		}
	}
}

func TestSearchInput(t *testing.T) {
	for _, width := range []int{638, 320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := tester(t, "input-group", width, 384)
			field, ok := tt.AccessByRole(ui.RoleTextField, "")
			if !ok || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > float32(width) {
				t.Fatalf("search input missing or outside preview: %+v", field)
			}
			tt.ClickAt(ui.Point{X: field.Bounds.X + 8, Y: field.Bounds.Y + 12})
			tt.Type("settings")
			if field, ok := tt.AccessByRole(ui.RoleTextField, ""); !ok || field.Value != "settings" {
				t.Fatalf("expected editable search input, got %q", field.Value)
			}
		})
	}
}

func TestSearchInputResponsiveWidth(t *testing.T) {
	var widths []float32
	for _, viewport := range []int{320, 400, 638} {
		tt := tester(t, "input-group", viewport, 384)
		field, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatalf("search input missing at width %d", viewport)
		}
		widths = append(widths, field.Bounds.W)
	}
	if widths[1] <= widths[0] || widths[2] >= widths[1] {
		t.Fatalf("expected full width on small previews and 3/4 width on large previews, got %v", widths)
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	for _, width := range []int{638, 320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := tester(t, "rtl", width, 440)
			languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
			current := 1
			for _, next := range []int{1, 0, 2, 1} {
				if current != next {
					for _, label := range []string{languages[current], languages[next]} {
						if err := tt.Click(label); err != nil {
							t.Fatal(err)
						}
					}
				}
				current = next
				copy := projectLocales[next]
				title, titleOK := tt.Find(copy.title)
				create, createOK := tt.Find(copy.create)
				importProject, importOK := tt.Find(copy.importProject)
				if !titleOK || !createOK || !importOK || title.Y < 64 || create.Y != importProject.Y {
					t.Fatalf("%s: incomplete project layout, have %q", languages[next], tt.Texts())
				}
				if (create.X > importProject.X) != (next != 0) {
					t.Fatalf("%s: project actions have incorrect direction", languages[next])
				}
			}
		})
	}
}
