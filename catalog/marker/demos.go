package marker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	gitBranch = svg(`<line x1="6" x2="6" y1="3" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`)
	search    = svg(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	fileText  = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`)
	bookCheck = svg(`<path d="M12 21V7"/><path d="m16 12 2 2 4-4"/><path d="M22 6V4a1 1 0 0 0-1-1h-5a4 4 0 0 0-4 4 4 4 0 0 0-4-4H3a1 1 0 0 0-1 1v13a1 1 0 0 0 1 1h6a3 3 0 0 1 3 3 3 3 0 0 1 3-3h6a1 1 0 0 0 1-1v-1.3"/>`)
	rotateCcw = svg(`<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>`)
)

// stack is the docs' column: max-w-sm with the demos' vertical rhythm.
func stack(c *ui.Context, gap float32, content func()) {
	ui.Column(c).Width(384).Gap(gap).PaddingY(48).Children(content)
}

func Demo(c *ui.Context) {
	stack(c, 32, func() {
		components.Marker(c, components.MarkerDefault, func() {
			components.MarkerIcon(c, gitBranch)
			components.MarkerContent(c, "Switched to a new branch")
		})
		components.MarkerWith(c, components.MarkerProps{Status: true}, func() {
			components.Spinner(c)
			components.MarkerContentWith(c, "Thinking...", components.MarkerContentProps{Shimmer: true})
		})
		components.Marker(c, components.MarkerSeparator, func() {
			components.MarkerContent(c, "Conversation compacted")
		})
		components.Marker(c, components.MarkerDefault, func() {
			components.MarkerIcon(c, search)
			components.MarkerContent(c, "Explored 4 files")
		})
	})
}

func Variants(c *ui.Context) {
	stack(c, 32, func() {
		components.Marker(c, components.MarkerDefault, func() {
			components.MarkerContent(c, "A default marker for inline notes.")
		})
		components.Marker(c, components.MarkerSeparator, func() {
			components.MarkerContent(c, "A separator marker")
		})
		components.Marker(c, components.MarkerBorder, func() {
			components.MarkerContent(c, "A border marker for row boundaries.")
		})
	})
}

func Status(c *ui.Context) {
	stack(c, 32, func() {
		components.MarkerWith(c, components.MarkerProps{Status: true}, func() {
			components.Spinner(c)
			components.MarkerContent(c, "Compacting conversation")
		})
		components.MarkerWith(c, components.MarkerProps{Variant: components.MarkerSeparator, Status: true}, func() {
			components.Spinner(c)
			components.MarkerContent(c, "Running tests")
		})
	})
}

func Shimmer(c *ui.Context) {
	stack(c, 32, func() {
		components.MarkerWith(c, components.MarkerProps{Status: true}, func() {
			components.MarkerContentWith(c, "Thinking...", components.MarkerContentProps{Shimmer: true})
		})
		components.MarkerWith(c, components.MarkerProps{Variant: components.MarkerSeparator, Status: true}, func() {
			components.MarkerContentWith(c, "Reading 4 files", components.MarkerContentProps{Shimmer: true})
		})
	})
}

func Separator(c *ui.Context) {
	stack(c, 32, func() {
		for _, t := range []string{"Today", "Worked for 42s", "Conversation compacted"} {
			components.Marker(c, components.MarkerSeparator, func() {
				components.MarkerContent(c, t)
			})
		}
	})
}

func Border(c *ui.Context) {
	stack(c, 12, func() {
		components.Marker(c, components.MarkerBorder, func() {
			components.MarkerIcon(c, gitBranch)
			components.MarkerContent(c, "Switched to release-candidate")
		})
		components.Marker(c, components.MarkerBorder, func() {
			components.MarkerIcon(c, search)
			components.MarkerContent(c, "Reviewed 8 related files")
		})
		components.Marker(c, components.MarkerBorder, func() {
			components.MarkerIcon(c, fileText)
			components.MarkerContent(c, "Opened implementation notes")
		})
	})
}

func Icon(c *ui.Context) {
	stack(c, 48, func() {
		components.Marker(c, components.MarkerDefault, func() {
			components.MarkerIcon(c, gitBranch)
			components.MarkerContent(c, "Switched to a new branch")
		})
		components.Marker(c, components.MarkerSeparator, func() {
			components.MarkerIcon(c, search)
			components.MarkerContent(c, "Explored 4 files")
		})
		components.MarkerWith(c, components.MarkerProps{Column: true}, func() {
			components.MarkerIcon(c, bookCheck)
			components.MarkerContent(c, "Syncing completed")
		})
	})
}

func LinkButton(c *ui.Context) {
	stack(c, 32, func() {
		components.MarkerWith(c, components.MarkerProps{Href: "#links-and-buttons"}, func() {
			components.MarkerIcon(c, gitBranch)
			components.MarkerContent(c, "View the pull request")
		})
		revert := components.MarkerWith(c, components.MarkerProps{Button: true}, func() {
			components.MarkerIcon(c, rotateCcw)
			components.MarkerContent(c, "Revert this change")
		})
		if revert.Clicked() {
			components.ToastShow(c, "You clicked the revert button", "")
		}
		components.ToastHost(c)
	})
}
