package home

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// frame renders Showcase at width×height and lets its two-frame height
// measurement settle, returning the tester and the height it reported.
func frame(t *testing.T, width, height int) (*ui.Tester, float32) {
	t.Helper()
	showcaseWidth, showcaseHeight = 0, 0
	tt := ui.NewTester(func() {
		theme.Apply()
		Showcase()
	}, float32(width), float32(height))
	tt.Frame()
	return tt, showcaseHeight
}

// The site's CardsDemo adds its last column at md, the finance column at lg
// and the milestone column at 1400, never below.
func TestShowcaseBreakpoints(t *testing.T) {
	for _, tc := range []struct {
		width                      int
		first, second, third, last bool
	}{
		{375, true, false, false, false},
		{767, true, false, false, false},
		{768, true, false, false, true},
		{1023, true, false, false, true},
		{1024, true, true, false, true},
		{1399, true, true, false, true},
		{1400, true, true, true, true},
		{1600, true, true, true, true},
	} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			tt, _ := frame(t, tc.width, 4000)
			for _, c := range []struct {
				text string
				want bool
			}{
				{"Savings Targets", tc.first},
				{"Contribution History", tc.second},
				{"Set a new milestone", tc.third},
				{"New Chat", tc.last},
			} {
				if got := tt.HasText(c.text); got != c.want {
					t.Fatalf("%q shown = %v, want %v", c.text, got, c.want)
				}
			}
		})
	}
}

// Columns keep the site's equal card widths and gaps at each breakpoint.
func TestShowcaseColumnGeometry(t *testing.T) {
	// Column titles sit at the same inset from their card's left edge, so the
	// distance between adjacent columns is the card width plus the gap.
	for _, tc := range []struct {
		width   int
		a, b    string
		spacing float32
	}{
		{768, "Savings Targets", "New Chat", 320 + 32},
		{1024, "Savings Targets", "Contribution History", (1024-48-2*24)/3 + 24},
		{1400, "Savings Targets", "Contribution History", 320 + 24},
		{1600, "Savings Targets", "Contribution History", 320 + 24},
	} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			tt, _ := frame(t, tc.width, 4000)
			a, ok := tt.Find(tc.a)
			if !ok {
				t.Fatalf("%q not found", tc.a)
			}
			b, ok := tt.Find(tc.b)
			if !ok {
				t.Fatalf("%q not found", tc.b)
			}
			if got := b.X - a.X; math.Abs(float64(got-tc.spacing)) > 1 {
				t.Fatalf("column spacing = %.2f, want %.2f", got, tc.spacing)
			}
		})
	}
}

// Wider than 1400 the grid stays 1352 wide (four 320 cards, three 24 gaps),
// centered on the surface.
func TestShowcaseCapsAndCentersGrid(t *testing.T) {
	atCap, _ := frame(t, 1400, 4000)
	wider, _ := frame(t, 1600, 4000)
	a, _ := atCap.Find("Savings Targets")
	b, _ := wider.Find("Savings Targets")
	if got, want := b.X-a.X, float32((1600-48-1352)/2); math.Abs(float64(got-want)) > 1 {
		t.Fatalf("left inset beyond 1400 = %.2f, want %.2f", got, want)
	}
}

// The reported height is the wall's content height, independent of the
// canvas's frame height, and taller when fewer columns fit.
func TestShowcaseReportsHeight(t *testing.T) {
	_, desktop := frame(t, 1600, 4000)
	_, mobile := frame(t, 375, 4000)
	_, clipped := frame(t, 375, 400)
	if desktop <= 0 || mobile <= 0 {
		t.Fatalf("no height reported: desktop %v, mobile %v", desktop, mobile)
	}
	if clipped != mobile {
		t.Fatalf("height depends on the frame: clipped %v, full %v", clipped, mobile)
	}
	if mobile == desktop {
		t.Fatalf("mobile and desktop layouts report the same height %v", mobile)
	}
	for _, width := range []int{375, 1600} {
		tt, h := frame(t, width, 4000)
		bottom := float32(0)
		for _, a := range tt.AccessAll() {
			if b := a.Bounds.Y + a.Bounds.H; b > bottom {
				bottom = b
			}
		}
		// The last card's own bottom padding and the surface's padding sit
		// below its lowest text.
		if bottom > h || h-bottom > 48 {
			t.Fatalf("at %d content bottom %.2f, reported height %.2f", width, bottom, h)
		}
	}
}
