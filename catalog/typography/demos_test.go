package typography

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesFitPreview(t *testing.T) {
	tests := []struct {
		name   string
		height int
		texts  []string
	}{
		{"demo", 500, []string{"The art of simplicity", "Simplicity is the ultimate sophistication.", "go get", "to install."}},
		{"headings", 340, []string{"Heading 1", "Heading 6"}},
		{"text", 288, []string{"Large text", "Muted text"}},
		{"lead", 288, []string{"Design is not just what it looks like. Design is how it works."}},
		{"inline-code", 288, []string{"Run", "go get", "to install."}},
		{"blockquote", 288, []string{"Simplicity is the ultimate sophistication."}},
		{"selectable", 288, []string{"Select this text", "The selection can span more than one text element."}},
	}
	for _, width := range []int{280, 638} {
		for _, tc := range tests {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				view, ok := registry.Get("typography/" + tc.name)
				if !ok {
					t.Fatal("example not registered")
				}
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20), s.Background(theme.TokensOf().Background), s.Font("Geist Variable, system-ui")).Children(func() { view() })
				}, float32(width), float32(tc.height))
				for _, text := range tc.texts {
					b, ok := tt.Find(text)
					if !ok {
						t.Fatalf("%q not found", text)
					}
					if b.X < 0 || b.Y < 0 || b.X+b.W > float32(width) || b.Y+b.H > float32(tc.height) {
						t.Errorf("%q outside preview: %+v", text, b)
					}
				}
			})
		}
	}
}

func TestSelectableCopiesAcrossElements(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Selectable() })
	}, float32(638), float32(288))
	first, ok := tt.Find("Drag across these paragraphs to select and copy them.")
	if !ok {
		t.Fatal("first paragraph not found")
	}
	last, ok := tt.Find("The selection can span more than one text element.")
	if !ok {
		t.Fatal("second paragraph not found")
	}
	tt.Press(ui.Point{X: first.X + 2, Y: first.Y + first.H/2}, 0)
	tt.MoveTo(ui.Point{X: last.X + last.W - 2, Y: last.Y + last.H/2})
	tt.Release(ui.Point{X: last.X + last.W - 2, Y: last.Y + last.H/2})
	tt.Key(ui.Cmd, ui.KeyC)
	copied := tt.Clipboard()
	if !strings.Contains(copied, "Drag across these paragraphs") ||
		!strings.Contains(copied, "The selection can span") {
		t.Fatalf("cross-element selection copied %q", copied)
	}
}
