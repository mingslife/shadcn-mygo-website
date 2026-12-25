package progress

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var fillMotion = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// animatedProgress keeps the accessible value current while the visual bar
// moves toward it. Its animation is disposed with the surrounding view.
func animatedProgress(value *ui.Signal[float64], width s.Length) {
	fill := ui.AnimateTo(func() float32 {
		return float32(max(0, min(100, value.Get())))
	}, fillMotion)
	ui.Dynamic(func() {
		components.Progress(float64(fill.Get())).Range(0, 100, value).Style(s.Width(width))
	})
}

// Demo is the docs hero: the bar starts at 13% and fills to 66% half a
// second in, width 60% of the frame.
func Demo() {
	value := ui.NewSignal(13.0)
	cancel := ui.Current().After(500*time.Millisecond, func() { value.Set(66) })
	ui.OnCleanup(cancel)
	animatedProgress(value, s.Percent(60))
}

// Label adds a label and value row above the bar.
func Label() {
	components.ProgressWith(56, components.ProgressProps{
		Label:     "Upload progress",
		ShowValue: true,
	}).Style(s.Width(s.Fill), s.MaxWidth(384))
}

// Controlled is a progress bar driven by a slider.
func Controlled() {
	controlled := ui.NewSignal(50.0)
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(384), s.Gap(16)).Children(func() {
		animatedProgress(controlled, s.Fill)
		components.Slider(controlled, 0, 100, components.SliderProps{Title: "Progress", Step: 1}).Style(s.Width(s.Fill))
	})
}

var rtlLanguage = ui.NewSignal("Arabic (العربية)")

// RTL switches the label and direction with the selected language.
func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(rtlLanguage, components.SelectProps{
				Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
				Width:   144, Title: "Language",
			})
		})
		ui.Dynamic(func() {
			label, value, dir := "تقدم الرفع", "٥٦%", components.DirectionRightToLeft
			switch rtlLanguage.Get() {
			case "English":
				label, value, dir = "Upload progress", "56%", components.DirectionLeftToRight
			case "Hebrew (עברית)":
				label, value = "התקדמות העלאה", "56%"
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() {
					components.ProgressWith(56, components.ProgressProps{Label: label, ShowValue: true, ValueText: value}).Style(s.Width(s.Fill), s.MaxWidth(384))
				})
			}).Style(s.Width(s.Fill), s.Grow(1))
		})
	})
}
