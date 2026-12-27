package aielements

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// formatTokens shortens a count to one decimal of thousands, dropping a
// trailing .0: 980 -> "980", 10660 -> "10.7k", 128000 -> "128k".
func formatTokens(v int) string {
	if v < 1000 {
		return strconv.Itoa(v)
	}
	out := strconv.FormatFloat(float64(v)/1000, 'f', 1, 64)
	return strings.TrimSuffix(out, ".0") + "k"
}

// ContextDemo shows the context window as one hover card: the used share, a
// progress bar and the input, output and reasoning counts.
func ContextDemo() {
	const (
		input, output, reasoning, limit = 8420, 1260, 980, 128000
	)
	used := input + output + reasoning
	percent := int(math.Round(float64(used) / float64(limit) * 100))
	open := ui.NewSignal(false)
	trigger := components.Button(fmt.Sprintf("%d%% context", percent), components.ButtonProps{
		Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
	}).Style(s.Radius(999))
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(48), s.Align(s.Center)).Children(func() {
		components.HoverCard(trigger, open, components.HoverCardProps{
			Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
		}, func() {
			tk := theme.TokensOf()
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Width(s.Fill)).Children(func() {
					ui.Text("Context").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
					ui.Text(formatTokens(used)+" / "+formatTokens(limit)).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				})
				components.Progress(float64(percent)).Style(s.Width(s.Fill))
				ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
					for _, row := range []struct {
						label string
						value int
					}{{"Input", input}, {"Output", output}, {"Reasoning", reasoning}} {
						ui.Row().Style(s.Justify(s.SpaceBetween), s.Gap(12), s.Width(s.Fill)).Children(func() {
							ui.Text(row.label).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
							ui.Text(formatTokens(row.value)).Style(s.FontSize(14), s.TextColor(tk.Foreground))
						})
					}
				})
			})
		})
	})
}
