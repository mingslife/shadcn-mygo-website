package trace

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("trace/" + name)
	if !ok {
		t.Fatalf("trace/%s is not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() { view() })
	}, float32(width), float32(700))
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
}

func TestRegisteredPreviews(t *testing.T) {
	for _, name := range []string{"demo", "static", "status", "description", "collapsible", "open", "link", "dialog", "sheet", "group", "sources", "steps", "commit", "turn", "thinking", "tool-calls"} {
		t.Run(name, func(t *testing.T) { preview(t, name, 320) })
	}
}

func TestOpenAndControlledState(t *testing.T) {
	tt := preview(t, "open", 320)
	if !tt.HasText("v24.18.0") || tt.HasText("10.33.4") {
		t.Fatal("unexpected initial open state")
	}
	click(t, tt, "Show the pnpm output")
	if !tt.HasText("10.33.4") || !tt.HasText("Hide the pnpm output") {
		t.Fatal("controlled output did not open")
	}
	click(t, tt, "Ran pnpm --version")
	if tt.HasText("10.33.4") || !tt.HasText("Show the pnpm output") {
		t.Fatal("trigger and button are not synchronized")
	}
}

func TestNestedStateAndSources(t *testing.T) {
	tt := preview(t, "steps", 320)
	click(t, tt, "Searched for the checkout build log")
	if !tt.HasText("vercel.com    github.com") {
		t.Fatal("nested details missing")
	}
	click(t, tt, "Looking into the slow deploy")
	click(t, tt, "Looking into the slow deploy")
	if !tt.HasText("vercel.com    github.com") {
		t.Fatal("nested open state was not preserved")
	}
	tt = preview(t, "sources", 320)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Install Astro | docs.astro.build"); !ok {
		t.Fatal("source is not a link")
	}
	click(t, tt, "Used 3 sources")
	if tt.HasText("create-astro | npmjs.com") {
		t.Fatal("sources did not close")
	}
}

func TestDialogAndSheet(t *testing.T) {
	tt := preview(t, "dialog", 320)
	click(t, tt, "Searched the web for cache keys")
	if !tt.HasText("Three results were used in the response.") {
		t.Fatal("dialog content missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "Caching build outputs"); !ok {
		t.Fatal("dialog result is not a link")
	}
	tt = preview(t, "sheet", 320)
	click(t, tt, "Explored 4 files")
	if !tt.HasText("apps/v4/package.json") {
		t.Fatal("sheet content missing")
	}
	tt = preview(t, "commit", 320)
	click(t, tt, "Added lib/auth/redirect.ts")
	if !tt.HasText("7 additions, 0 deletions") {
		t.Fatal("file diff sheet missing")
	}
}

func TestSimulatedConversation(t *testing.T) {
	tt := preview(t, "tool-calls", 320)
	click(t, tt, "Send message")
	if !tt.HasText("Running node --version") {
		t.Fatal("running state missing")
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("Failed to run pnpm --version") {
		t.Fatal("completed tool call missing")
	}
	click(t, tt, "Failed to run pnpm --version")
	if !tt.HasText("command not found: pnpm") {
		t.Fatal("tool error missing")
	}
	click(t, tt, "Reset")
	if !tt.HasText("Send message") || tt.HasText("Failed to run pnpm --version") {
		t.Fatal("reset failed")
	}
}

func TestNarrowLayout(t *testing.T) {
	for _, width := range []int{240, 320} {
		tt := preview(t, "sources", width)
		link, ok := tt.AccessByRole(ui.RoleLink, "Install Astro | docs.astro.build")
		if !ok || link.Bounds.X < 0 || link.Bounds.X+link.Bounds.W > float32(width) {
			t.Fatalf("width %d: source link out of bounds: %+v", width, link.Bounds)
		}
	}
}

func TestDocumentPreviewBounds(t *testing.T) {
	tests := []struct {
		name   string
		height int
		text   string
	}{
		{"demo", 520, "Replay"},
		{"static", 300, "Created branch fix/frozen-lockfile"},
		{"status", 300, "Run pnpm test"},
		{"description", 300, "Searched for useChat"},
		{"collapsible", 300, "Ran node --version"},
		{"open", 300, "Show the pnpm output"},
		{"link", 300, "Install Astro | docs.astro.build"},
		{"dialog", 420, "Searched the web for cache keys"},
		{"sheet", 420, "Explored 4 files"},
		{"group", 300, "Ran pnpm install"},
		{"sources", 300, "Settings: minimumReleaseAge | pnpm.io"},
		{"steps", 300, "Searching for the cache key"},
		{"commit", 420, "Added lib/auth/redirect.ts"},
		{"turn", 420, "Read apps/v4/lib/docs.ts"},
		{"thinking", 420, "Send message"},
		{"tool-calls", 420, "Send message"},
	}
	for _, width := range []int{320, 638} {
		for _, tc := range tests {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				view, _ := registry.Get("trace/" + tc.name)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
				}, float32(width), float32(tc.height))
				b, ok := tt.Find(tc.text)
				if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > float32(width) || b.Y+b.H > float32(tc.height) {
					t.Fatalf("%q outside %dx%d preview: %+v, found %v", tc.text, width, tc.height, b, ok)
				}
			})
		}
	}
}

func TestTraceRowsAlignAtEachLevel(t *testing.T) {
	tests := []struct {
		name        string
		texts       []string
		compact     string
		compactRole ui.AccessRole
	}{
		{"link", []string{"Read apps/v4/lib/docs.ts", "Install Astro | docs.astro.build"}, "Read apps/v4/lib/docs.ts", ui.RoleButton},
		{"sources", []string{"Install Astro | docs.astro.build", "create-astro | npmjs.com", "Settings: minimumReleaseAge | pnpm.io"}, "create-astro | npmjs.com", ui.RoleLink},
		{"steps", []string{"Searched for the checkout build log", "Read the last twelve deploys", "Searching for the cache key"}, "Read the last twelve deploys", ui.RoleButton},
		{"commit", []string{"Edited app/login/page.tsx", "Added lib/auth/redirect.ts"}, "Added lib/auth/redirect.ts", ui.RoleButton},
		{"turn", []string{"Thought", "Ran 2 commands, 1 failed", "Read apps/v4/lib/docs.ts"}, "Read apps/v4/lib/docs.ts", ui.RoleButton},
	}
	for _, width := range []int{320, 638} {
		for _, tc := range tests {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := preview(t, tc.name, width)
				info, ok := tt.AccessByRole(tc.compactRole, tc.compact)
				if !ok || info.Bounds.W >= min(float32(width-24), 384)-30 {
					t.Fatalf("%q should fit its content, got %+v", tc.compact, info.Bounds)
				}
				var start float32
				for i, text := range tc.texts {
					b, ok := tt.Find(text)
					if !ok {
						t.Fatalf("%q not found", text)
					}
					if i == 0 {
						start = b.X
					} else if math.Abs(float64(b.X-start)) > 1 {
						t.Errorf("%q starts at %v, want %v", text, b.X, start)
					}
				}
			})
		}
	}
}
