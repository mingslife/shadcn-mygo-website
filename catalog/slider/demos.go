package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var volume = 50.0

func Demo(c *ui.Context) {
	components.Slider(c, &volume, 0, 100, components.SliderProps{Title: "Volume"}).Width(320)
}
