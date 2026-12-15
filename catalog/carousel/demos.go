package carousel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var index int

// Demo is the docs' numbered slides with the round arrows either side.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	p := components.CarouselProps{Index: &index, Width: 280, Height: 160}
	slides := make([]func(), 5)
	for i := range slides {
		i := i
		slides[i] = func() {
			ui.Box(c).Fill().Padding(4).Children(func() {
				box := ui.Box(c).Fill().Radius(tk.Radius).Border(1, tk.Border).
					Background(tk.Background)
				box.Children(func() {
					col := ui.Column(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Center()
					col.Children(func() {
						ui.Text(c, strconv.Itoa(i+1)).FontSize(32).FontWeight(600).
							TextColor(tk.Foreground)
					})
				})
			})
		}
	}
	ui.Row(c).Center().Gap(12).Children(func() {
		components.CarouselPrev(c, p, len(slides))
		components.Carousel(c, p, slides)
		components.CarouselNext(c, p, len(slides))
	})
}
