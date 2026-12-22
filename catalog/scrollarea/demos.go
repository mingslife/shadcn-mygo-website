package scrollarea

import (
	"fmt"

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

func tagArea(c *ui.Context, title string) {
	tk := theme.TokensOf(c)
	components.ScrollArea(c, components.ScrollAreaProps{Height: 288, Width: 192}, func() {
		ui.Column(c).FillWidth().Padding(16).AlignItems(ui.Start).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(500).TextColor(tk.Foreground).MarginBottom(16)
			for i := 50; i >= 1; i-- {
				ui.Text(c, fmt.Sprintf("v1.2.0-beta.%d", i)).FontSize(14).TextColor(tk.Foreground)
				components.Separator(c, components.SeparatorHorizontal).MarginY(8)
			}
		})
	}).Border(1, tk.Border)
}

// Demo is the vertical list of fifty version tags.
func Demo(c *ui.Context) { tagArea(c, "Tags") }

// Horizontal shows the same Unsplash works as the official example.
func Horizontal(c *ui.Context) {
	tk := theme.TokensOf(c)
	w, _ := c.Size()
	components.ScrollArea(c, components.ScrollAreaProps{
		Width: min(384, max(1, w-40)), Height: 460, Horizontal: true,
	}, func() {
		ui.Row(c).Padding(16).Gap(16).Shrink(0).Children(func() {
			for _, work := range artworks {
				ui.Column(c).Width(300).Shrink(0).Children(func() {
					artworkImage(c, work.url).Size(300, 400).Radius(tk.Radius).Clip().
						Label("Photo by " + work.artist)
					ui.Row(c).PaddingTop(8).Children(func() {
						ui.Text(c, "Photo by ").FontSize(12).TextColor(tk.MutedForeground)
						ui.Text(c, work.artist).FontSize(12).FontWeight(600).TextColor(tk.Foreground)
					})
				})
			}
		})
	}).Border(1, tk.Border)
}

// RTL switches the heading and direction with the language selector.
func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		title, dir := "Tags", ui.LeftToRight
		switch *selected {
		case languages[1]:
			title, dir = "العلامات", ui.RightToLeft
		case languages[2]:
			title, dir = "תגיות", ui.RightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() { tagArea(c, title) })
		}).FillWidth().Grow(1)
	})
}
