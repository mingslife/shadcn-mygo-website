package progress

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var demoValue = ui.NewSignal(13.0)

// Demo is the docs hero: the bar starts at 13% and fills to 66% half a
// second in, width 60% of the frame.
func Demo() {
	ui.Effect(func() {
		if demoValue.Peek() == 13.0 {
			ui.Current().After(500*time.Millisecond, func() { demoValue.Set(66) })
		}
	})
	ui.Dynamic(func() {
		components.Progress(demoValue.Get()).Style(s.Width(s.Percent(60)))
	})
}

var labelValue = 56.0

// Label adds a label and value row above the bar.
func Label() {
	components.ProgressWith(labelValue, components.ProgressProps{
		Label:     "Upload progress",
		ShowValue: true,
	}).Style(s.Width(384))
}

var controlled = ui.NewSignal(50.0)

// Controlled is a progress bar driven by a slider.
func Controlled() {
	ui.Column().Style(s.Width(384), s.Gap(16)).Children(func() {
		ui.Dynamic(func() {
			components.Progress(controlled.Get()).Style(s.Width(s.Fill))
		})
		components.Slider(controlled, 0, 100, components.SliderProps{Title: "Progress"}).Style(s.Width(s.Fill))
	})
}

// RTL lays the label row right to left, with Arabic numerals for the value.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.ProgressWith(56, components.ProgressProps{
			Label:     "تقدم الرفع",
			ShowValue: true,
			ValueText: "٥٦%",
		}).Style(s.Width(384))
	})
}
