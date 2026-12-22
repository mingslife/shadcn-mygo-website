package carousel

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoIndex, sizeIndex, spacingIndex, orientationIndex = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	apiIndex, pluginIndex, rtlIndex                      = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
)

// Demo is the docs' five numbered squares with the round arrows either side.
func Demo() {
	p := components.CarouselProps{Index: demoIndex, Width: 260, Height: 260}
	rowWithArrows(p, 5, numberSlides(5, 36, nil))
}

// Size fits two slides per view (basis-1/2), stepping a window at a time.
func Size() {
	p := components.CarouselProps{Index: sizeIndex, Width: 336, Height: 172, Visible: 2}
	rowWithArrows(p, 5, numberSlides(5, 30, nil))
}

// Spacing is the size demo with the pl-1 gaps the docs' -ml-1/pl-4 pattern
// leaves between items — numberSlides' 4 padding already draws them; here
// three fit per view as basis-1/3.
func Spacing() {
	p := components.CarouselProps{Index: spacingIndex, Width: 336, Height: 116, Visible: 3}
	rowWithArrows(p, 5, numberSlides(5, 24, nil))
}

// Orientation glides the slides vertically, two per view (basis-1/2 of the
// 270 high track).
func Orientation() {
	p := components.CarouselProps{Index: orientationIndex, Width: 260, Height: 270, Visible: 2, Vertical: true}
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		components.CarouselPrev(p, 5)
		components.Carousel(p, numberSlides(5, 30, nil))
		components.CarouselNext(p, 5)
	})
}

// API shows the selected snap under the carousel, as api.selectedScrollSnap.
func API() {
	p := components.CarouselProps{Index: apiIndex, Width: 260, Height: 260}
	ui.Column().Style(s.Gap(8)).Children(func() {
		rowWithArrows(p, 5, numberSlides(5, 36, nil))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8, 0, 8, 0)).Children(func() {
			ui.Dynamic(func() {
				ui.Text("Slide "+strconv.Itoa(apiIndex.Get()+1)+" of 5").Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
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
	p := components.CarouselProps{Index: pluginIndex, Width: 260, Height: 260, Loop: true}
	e := ui.Box()
	e.OnHover(func(in bool) { hovered.Set(in) })
	e.Children(func() {
		rowWithArrows(p, 5, numberSlides(5, 36, nil))
	})
}

// RTL glides right to left with Arabic-Indic numerals.
func RTL() {
	p := components.CarouselProps{Index: rtlIndex, Width: 260, Height: 260}
	arabic := []string{"٠", "١", "٢", "٣", "٤", "٥", "٦", "٧", "٨", "٩"}
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		rowWithArrows(p, 5, numberSlides(5, 36, func(n int) string {
			return arabic[n]
		}))
	})
}
