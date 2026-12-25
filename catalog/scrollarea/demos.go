package scrollarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var artworks = []struct{ artist, url string }{
	{"Ornella Binni", "https://images.unsplash.com/photo-1465869185982-5a1a7522cbcb?auto=format&fit=crop&w=300&q=80"},
	{"Tom Byrom", "https://images.unsplash.com/photo-1548516173-3cabfa4607e9?auto=format&fit=crop&w=300&q=80"},
	{"Vladimir Malyavko", "https://images.unsplash.com/photo-1494337480532-3725c85fd2ab?auto=format&fit=crop&w=300&q=80"},
}

var artworkImage = netimage.Image

func tagArea(title string) {
	tk := theme.TokensOf()
	components.ScrollArea(components.ScrollAreaProps{Height: 288, Width: 192}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Align(s.Start)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14), s.TextColor(tk.Foreground), s.Margin(0, 0, 16, 0))
			for i := 50; i >= 1; i-- {
				ui.Textf("v1.2.0-beta.%d", i).Style(s.FontSize(14), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
				components.Separator(components.SeparatorHorizontal).Style(s.MarginY(8))
			}
		})
	}).Style(s.BorderWidth(1), s.BorderColor(tk.Border))
}

// Demo is the vertical list of fifty version tags.
func Demo() { tagArea("Tags") }

// Horizontal shows the same Unsplash works as the official example.
func Horizontal() {
	tk := theme.TokensOf()
	w := ui.Current().Size().Get().Width
	components.ScrollArea(components.ScrollAreaProps{
		Width: min(384, max(1, w-40)), Height: 460, Horizontal: true,
	}, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16), s.NoShrink(true)).Children(func() {
			for _, work := range artworks {
				ui.Column().Style(s.Width(300), s.NoShrink(true)).Children(func() {
					artworkImage(work.url).Style(s.Width(300), s.Height(400)).Style(s.Radius(tk.Radius)).Style(s.Overflow(s.Clip)).
						Label("Photo by " + work.artist)
					ui.Row().Style(s.Padding(8, 0, 0, 0)).Children(func() {
						ui.Text("Photo by ").Style(s.FontSize(12), s.FixedLineHeight(16), s.TextColor(tk.MutedForeground))
						ui.Text(work.artist).Style(s.FontSize(12), s.FontWeight(600), s.FixedLineHeight(16), s.TextColor(tk.Foreground))
					})
				})
			}
		})
	}).Style(s.BorderWidth(1), s.BorderColor(tk.Border))
}

// RTL switches the heading and direction with the language selector.
func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			title, dir := "Tags", ui.LeftToRight
			switch selected.Get() {
			case languages[1]:
				title, dir = "العلامات", ui.RightToLeft
			case languages[2]:
				title, dir = "תגיות", ui.RightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { tagArea(title) })
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
