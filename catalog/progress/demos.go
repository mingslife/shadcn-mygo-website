package progress

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	demoAt    time.Time
	demoValue = 13.0
)

// Demo is the docs hero: the bar starts at 13% and fills to 66% half a
// second in, width 60% of the frame.
func Demo(c *ui.Context) {
	now := c.Now()
	if demoAt.IsZero() {
		demoAt = now.Add(500 * time.Millisecond)
		c.After(500 * time.Millisecond)
	}
	if !now.Before(demoAt) {
		demoValue = 66
	}
	components.Progress(c, demoValue).WidthPercent(60)
}

var labelValue = 56.0

// Label adds a label and value row above the bar.
func Label(c *ui.Context) {
	components.ProgressWith(c, labelValue, components.ProgressProps{
		Label:     "Upload progress",
		ShowValue: true,
	}).Width(384)
}

var controlled = 50.0

// Controlled is a progress bar driven by a slider.
func Controlled(c *ui.Context) {
	ui.Column(c).Width(384).Gap(16).Children(func() {
		components.Progress(c, controlled).FillWidth()
		components.Slider(c, &controlled, 0, 100, components.SliderProps{Title: "Progress"}).FillWidth()
	})
}

// RTL lays the label row right to left, with Arabic numerals for the value.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.ProgressWith(c, 56, components.ProgressProps{
			Label:     "تقدم الرفع",
			ShowValue: true,
			ValueText: "٥٦%",
		}).Width(384)
	})
}
