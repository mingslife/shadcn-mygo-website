package carousel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// numberSlides builds the docs' numbered card slides: a bordered square with
// the index centered, padded 4 as the CarouselItem's p-1.
func numberSlides(c *ui.Context, n int, font float32, label func(int) string) []func() {
	slides := make([]func(), n)
	for i := range slides {
		i := i
		slides[i] = func() {
			tk := theme.TokensOf(c)
			ui.Box(c).Fill().Padding(4).Children(func() {
				box := ui.Box(c).Fill().Radius(tk.Radius+2).
					Border(1, tk.Foreground.Alpha(0.1)).Background(tk.Background)
				box.Children(func() {
					col := ui.Column(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Center()
					col.Children(func() {
						text := strconv.Itoa(i + 1)
						if label != nil {
							text = label(i + 1)
						}
						ui.Text(c, text).FontSize(font).FontWeight(600).TextColor(tk.Foreground)
					})
				})
			})
		}
	}
	return slides
}

// rowWithArrows lays the arrows on either side of the viewport, as the
// absolute CarouselPrevious/CarouselNext.
func rowWithArrows(c *ui.Context, p components.CarouselProps, n int, slides []func()) {
	ui.Row(c).Center().Gap(12).Children(func() {
		components.CarouselPrev(c, p, n)
		components.Carousel(c, p, slides)
		components.CarouselNext(c, p, n)
	})
}
