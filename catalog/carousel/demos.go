package carousel

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoIndex        = ui.NewSignal(0)
	sizeIndex        = ui.NewSignal(0)
	spacingIndex     = ui.NewSignal(0)
	orientationIndex = ui.NewSignal(0)
	apiIndex         = ui.NewSignal(0)
	pluginIndex      = ui.NewSignal(0)
	rtlIndex         = ui.NewSignal(0)
)

// Demo is the docs' five numbered cards with the round arrows either side.
func Demo() {
	p := components.CarouselProps{Index: demoIndex, Width: 320, Height: 352}
	ui.Column().Children(func() {
		withArrows(p, 5, numberSlides(5, 36, true, nil))
	})
}

// Size fits three slides per view (basis-1/3 on desktop), stepping a window
// at a time.
func Size() {
	p := components.CarouselProps{Index: sizeIndex, Width: 384, Height: 149, Visible: 3}
	withArrows(p, 5, numberSlides(5, 30, true, nil))
}

// Spacing is the size demo with the pl-1 gaps the docs' -ml-1/pl-1 pattern
// leaves between items.
func Spacing() {
	p := components.CarouselProps{Index: spacingIndex, Width: 384, Height: 157, Visible: 3, Gap: 4}
	withArrows(p, 5, numberSlides(5, 24, true, nil))
}

// Orientation glides the slides vertically, two per view.
func Orientation() {
	p := components.CarouselProps{Index: orientationIndex, Width: 320, Height: 266, Visible: 2, Vertical: true, Gap: 4}
	ui.Column().Children(func() {
		withArrows(p, 5, numberSlides(5, 30, false, nil))
	})
}

// API shows the selected snap under the carousel, as api.selectedScrollSnap.
func API() {
	p := components.CarouselProps{Index: apiIndex, Width: 320, Height: 352}
	ui.Column().Style(s.Width(320)).Children(func() {
		withArrows(p, 5, apiSlides(5, 36))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8, 0, 8, 0)).Children(func() {
			ui.Dynamic(func() {
				ui.Text("Slide "+itoa(apiIndex.Get()+1)+" of 5").Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
			})
		})
	})
}

// Plugin autoplays every 2 s, pausing while the pointer rests on the
// carousel, as embla-carousel-autoplay with stopOnInteraction.
func Plugin() {
	hovered := ui.NewSignal(false)
	tick := ui.NewSignal(0)
	ui.Effect(func() {
		_ = tick.Get()
		if hovered.Get() {
			return
		}
		cancel := ui.Current().After(2*time.Second, func() {
			pluginIndex.Update(func(i int) int { return (i + 1) % 5 })
			tick.Set(tick.Peek() + 1)
		})
		ui.OnCleanup(cancel)
	})
	p := components.CarouselProps{Index: pluginIndex, Width: 320, Height: 352, Loop: true}
	e := ui.Box()
	e.OnHover(func(in bool) { hovered.Set(in) })
	e.Children(func() {
		withArrows(p, 5, numberSlides(5, 36, true, nil))
	})
}

// RTL glides right to left with Arabic-Indic numerals.
func RTL() {
	p := components.CarouselProps{Index: rtlIndex, Width: 320, Height: 352}
	arabic := []string{"٠", "١", "٢", "٣", "٤", "٥", "٦", "٧", "٨", "٩"}
	components.DirectionProvider(direction.RightToLeft, func() {
		withArrows(p, 5, numberSlides(5, 36, true, func(n int) string {
			if n >= 0 && n < len(arabic) {
				return arabic[n]
			}
			return ""
		}))
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
