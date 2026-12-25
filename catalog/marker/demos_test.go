package marker

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDemoFitsNarrowPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(Demo)
	}, 240, 400)
	for _, text := range []string{"Switched to a new branch", "Thinking...", "Conversation compacted", "Explored 4 files"} {
		bounds, ok := tt.Find(text)
		if !ok {
			t.Errorf("missing %q", text)
			continue
		}
		if bounds.X < 0 || bounds.X+bounds.W > 240 {
			t.Errorf("%q overflows the preview: %+v", text, bounds)
		}
	}
}
