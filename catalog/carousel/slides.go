package carousel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// numberSlides builds the docs' numbered card slides: a bordered square with
// the index centered, padded 4 as the CarouselItem's p-1.
func numberSlides(n int, font float32, label func(int) string) []func() {
	slides := make([]func(), n)
	for i := range slides {
		i := i
		slides[i] = func() {
			tk := theme.TokensOf()
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4)).Children(func() {
				box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(tk.Radius+2), s.BorderWidth(1), s.BorderColor(tk.Foreground.Alpha(0.1)), s.Background(tk.Background))
				box.Children(func() {
					col := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center))
					col.Children(func() {
						text := strconv.Itoa(i + 1)
						if label != nil {
							text = label(i + 1)
						}
						ui.Text(text).Style(s.FontSize(font), s.FontWeight(600), s.TextColor(tk.Foreground))
					})
				})
			})
		}
	}
	return slides
}

// rowWithArrows lays the arrows on either side of the viewport, as the
// absolute CarouselPrevious/CarouselNext.
func rowWithArrows(p components.CarouselProps, n int, slides []func()) {
	ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		components.CarouselPrev(p, n)
		components.Carousel(p, slides)
		components.CarouselNext(p, n)
	})
}
