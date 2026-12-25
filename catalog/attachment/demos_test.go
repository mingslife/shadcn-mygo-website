package attachment

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestExamplesRender(t *testing.T) {
	tests := []struct {
		name string
		view func()
		text []string
	}{
		{"demo", Demo, []string{"workspace.png", "sales-dashboard.pdf", "message-renderer.tsx"}},
		{"image", Image, []string{"workspace.png", "desk-reference.jpg"}},
		{"group", GroupDemo, []string{"briefing-notes.pdf", "workspace.png"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := ui.NewTester(tt.view, 900, 600)
			for _, text := range tt.text {
				if _, ok := view.Find(text); !ok {
					t.Errorf("missing %q: %q", text, view.Texts())
				}
			}
		})
	}
}
