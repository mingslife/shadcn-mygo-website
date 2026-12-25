package carousel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// numberCard draws one docs slide: a Card holding a square (or plain) content
// area with the index centered, padded 4 as the CarouselItem's p-1.
func numberCard(n int, font float32, square bool, label func(int) string) ui.Element {
	tk := theme.TokensOf()
	text := strconv.Itoa(n)
	if label != nil {
		text = label(n)
	}
	card := components.Card(func() {
		attrs := []s.Attr{
			s.Padding(24),
			s.Align(s.Center), s.Justify(s.Center),
			s.Width(s.Fill),
		}
		if square {
			attrs = append(attrs, s.AspectRatio(1))
		}
		components.CardContent(func() {
			ui.Text(text).Style(s.FontSize(font), s.FontWeight(600), s.TextColor(tk.Foreground), s.SingleLine(true))
		}).Style(attrs...)
	})
	return card
}

// paddedSlide wraps a Card in the docs' p-1 div.
func paddedSlide(n int, font float32, square bool, label func(int) string) func() {
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(4)).Children(func() {
			card := numberCard(n, font, square, label)
			card.Style(s.Width(s.Fill))
		})
	}
}

// numberSlides builds the docs' numbered card slides.
func numberSlides(n int, font float32, square bool, label func(int) string) []func() {
	slides := make([]func(), n)
	for i := range slides {
		i := i
		slides[i] = paddedSlide(i+1, font, square, label)
	}
	return slides
}

// apiSlides is the API demo's slides: the Card carries m-px instead of the
// item's p-1 wrapper.
func apiSlides(n int, font float32) []func() {
	slides := make([]func(), n)
	for i := range slides {
		i := i
		slides[i] = func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(1)).Children(func() {
				card := numberCard(i+1, font, true, nil)
				card.Style(s.Width(s.Fill))
			})
		}
	}
	return slides
}

// withArrows places the round arrows outside the viewport, as the docs'
// CarouselPrevious/CarouselNext: 20 from the viewport, vertically centered or
// above/below when vertical.
func withArrows(p components.CarouselProps, n int, slides []func()) ui.Element {
	w, h := p.Width, p.Height
	box := ui.Box().Style(s.Width(w), s.Height(h), s.Position(s.Relative), s.NoShrink(true))
	box.Children(func() {
		components.Carousel(p, slides)
		prev := components.CarouselPrev(p, n)
		next := components.CarouselNext(p, n)
		if p.Vertical {
			prev.Style(s.Position(s.Absolute), s.Left((w-28)/2), s.Top(-48))
			next.Style(s.Position(s.Absolute), s.Left((w-28)/2), s.Top(h+20))
		} else if direction.RTL() {
			// In RTL the arrows swap sides, as the docs' ui-rtl carousel.
			prev.Style(s.Position(s.Absolute), s.Left(w+20), s.Top((h-28)/2))
			next.Style(s.Position(s.Absolute), s.Left(-48), s.Top((h-28)/2))
		} else {
			prev.Style(s.Position(s.Absolute), s.Left(-48), s.Top((h-28)/2))
			next.Style(s.Position(s.Absolute), s.Left(w+20), s.Top((h-28)/2))
		}
	})
	return box
}
