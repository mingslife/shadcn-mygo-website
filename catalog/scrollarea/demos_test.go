package scrollarea

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(view func(), w, h int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(w), float32(h))
}

func TestDemoTagsAndScrolling(t *testing.T) {
	view, ok := registry.Get("scroll-area/demo")
	if !ok {
		t.Fatal("demo not registered")
	}
	tt := tester(view, 638, 384)
	title, ok := tt.Find("Tags")
	if !ok || title.X < 220 || title.X > 260 || title.Y < 60 || title.Y > 85 {
		t.Fatalf("title not in centered area: %v, found %v", title, ok)
	}
	for i := 1; i <= 50; i++ {
		if _, ok := tt.Find(fmt.Sprintf("v1.2.0-beta.%d", i)); !ok {
			t.Fatalf("missing tag %d", i)
		}
	}
	before, _ := tt.Find("v1.2.0-beta.45")
	tt.Scroll(ui.Point{X: 319, Y: 192}, 0, 120)
	after, _ := tt.Find("v1.2.0-beta.45")
	if after.Y >= before.Y-50 {
		t.Fatalf("vertical scrolling did not move tags: %v -> %v", before, after)
	}
}

func TestHorizontalArtworkAndScroll(t *testing.T) {
	// Do not make network requests in the headless test.
	original := artworkImage
	artworkImage = func(_ string, _ ...netimage.Options) ui.Element {
		return ui.Box().Role(ui.RoleImage)
	}
	defer func() { artworkImage = original }()
	view, ok := registry.Get("scroll-area/horizontal")
	if !ok {
		t.Fatal("horizontal demo not registered")
	}
	tt := tester(view, 638, 520)
	for _, work := range artworks {
		if _, ok := tt.Find("Photo by " + work.artist); !ok {
			t.Fatalf("missing image label for %s", work.artist)
		}
	}
	before, _ := tt.Find("Photo by Ornella Binni")
	if before.X < 140 || before.X > 155 || before.Y < 40 || before.Y > 55 {
		t.Fatalf("horizontal area not centered: %v", before)
	}
	beforeNext, _ := tt.Find("Photo by Tom Byrom")
	tt.Scroll(ui.Point{X: 319, Y: 260}, 200, 0)
	after, _ := tt.Find("Photo by Tom Byrom")
	if after.X >= beforeNext.X-100 {
		t.Fatalf("horizontal scrolling did not move artwork: %v -> %v", beforeNext, after)
	}
}

func TestRTLLanguagesAndScrolling(t *testing.T) {
	view, ok := registry.Get("scroll-area/rtl")
	if !ok {
		t.Fatal("RTL demo not registered")
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { view() })
	}, float32(638), float32(432))
	ar, ok := tt.Find("العلامات")
	if !ok || ar.X < 300 {
		t.Fatalf("Arabic heading is not aligned right: %v, found %v", ar, ok)
	}
	before, _ := tt.Find("v1.2.0-beta.45")
	tt.Scroll(ui.Point{X: 319, Y: 248}, 0, 120)
	after, _ := tt.Find("v1.2.0-beta.45")
	if after.Y >= before.Y-50 {
		t.Fatalf("RTL scrolling did not move tags: %v -> %v", before, after)
	}
	for _, label := range []string{"Arabic (العربية)", "English"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	en, ok := tt.Find("Tags")
	if !ok || en.X > 260 {
		t.Fatalf("English heading is not aligned left: %v, found %v", en, ok)
	}
	for _, label := range []string{"English", "Hebrew (עברית)"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	he, ok := tt.Find("תגיות")
	if !ok || he.X < 300 {
		t.Fatalf("Hebrew heading is not aligned right: %v, found %v", he, ok)
	}
}
