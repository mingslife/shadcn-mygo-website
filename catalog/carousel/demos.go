package carousel

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoIndex, sizeIndex, spacingIndex, orientationIndex int
	apiIndex, pluginIndex, rtlIndex                      int
)

// Demo is the docs' five numbered squares with the round arrows either side.
func Demo(c *ui.Context) {
	p := components.CarouselProps{Index: &demoIndex, Width: 260, Height: 260}
	rowWithArrows(c, p, 5, numberSlides(c, 5, 36, nil))
}

// Size fits two slides per view (basis-1/2), stepping a window at a time.
func Size(c *ui.Context) {
	p := components.CarouselProps{Index: &sizeIndex, Width: 336, Height: 172, Visible: 2}
	rowWithArrows(c, p, 5, numberSlides(c, 5, 30, nil))
}

// Spacing is the size demo with the pl-1 gaps the docs' -ml-1/pl-4 pattern
// leaves between items — numberSlides' 4 padding already draws them; here
// three fit per view as basis-1/3.
func Spacing(c *ui.Context) {
	p := components.CarouselProps{Index: &spacingIndex, Width: 336, Height: 116, Visible: 3}
	rowWithArrows(c, p, 5, numberSlides(c, 5, 24, nil))
}

// Orientation glides the slides vertically, two per view (basis-1/2 of the
// 270 high track).
func Orientation(c *ui.Context) {
	p := components.CarouselProps{Index: &orientationIndex, Width: 260, Height: 270, Visible: 2, Vertical: true}
	ui.Column(c).Center().Gap(12).Children(func() {
		components.CarouselPrev(c, p, 5)
		components.Carousel(c, p, numberSlides(c, 5, 30, nil))
		components.CarouselNext(c, p, 5)
	})
}

// API shows the selected snap under the carousel, as api.selectedScrollSnap.
func API(c *ui.Context) {
	p := components.CarouselProps{Index: &apiIndex, Width: 260, Height: 260}
	ui.Column(c).Gap(8).Children(func() {
		rowWithArrows(c, p, 5, numberSlides(c, 5, 36, nil))
		ui.Row(c).FillWidth().Justify(ui.Center).PaddingY(8).Children(func() {
			ui.Text(c, "Slide "+strconv.Itoa(apiIndex+1)+" of 5").FontSize(14).
				TextColor(theme.TokensOf(c).MutedForeground)
		})
	})
}

// Plugin autoplays every 2 s, pausing while the pointer rests on the
// carousel, as embla-carousel-autoplay with stopOnInteraction.
var pluginNext time.Time

func Plugin(c *ui.Context) {
	p := components.CarouselProps{Index: &pluginIndex, Width: 260, Height: 260, Loop: true}
	e := ui.Box(c)
	e.Children(func() {
		rowWithArrows(c, p, 5, numberSlides(c, 5, 36, nil))
	})
	now := c.Now()
	if pluginNext.IsZero() {
		pluginNext = now.Add(2 * time.Second)
	}
	if e.Hovered() {
		pluginNext = now.Add(2 * time.Second)
	} else if !now.Before(pluginNext) {
		pluginNext = now.Add(2 * time.Second)
		pluginIndex = (pluginIndex + 1) % 5
	}
	c.After(time.Until(pluginNext))
}

// RTL glides right to left with Arabic-Indic numerals.
func RTL(c *ui.Context) {
	p := components.CarouselProps{Index: &rtlIndex, Width: 260, Height: 260}
	arabic := []string{"٠", "١", "٢", "٣", "٤", "٥", "٦", "٧", "٨", "٩"}
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		rowWithArrows(c, p, 5, numberSlides(c, 5, 36, func(n int) string {
			return arabic[n]
		}))
	})
}
