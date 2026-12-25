package marker

import (
	s "github.com/egoist/mygo/style"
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
func stack(gap float32, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(384), s.Gap(gap), s.Padding(48, 0, 48, 0)).Children(content)
}

func Demo() {
	stack(32, func() {
		components.Marker(components.MarkerDefault, func() {
			components.MarkerIcon(gitBranch)
			components.MarkerContent("Switched to a new branch")
		})
		components.MarkerWith(components.MarkerProps{Status: true}, func() {
			components.Spinner()
			components.MarkerContentWith("Thinking...", components.MarkerContentProps{Shimmer: true})
		})
		components.Marker(components.MarkerSeparator, func() {
			components.MarkerContent("Conversation compacted")
		})
		components.Marker(components.MarkerDefault, func() {
			components.MarkerIcon(search)
			components.MarkerContent("Explored 4 files")
		})
	})
}

func Variants() {
	stack(32, func() {
		components.Marker(components.MarkerDefault, func() {
			components.MarkerContent("A default marker for inline notes.")
		})
		components.Marker(components.MarkerSeparator, func() {
			components.MarkerContent("A separator marker")
		})
		components.Marker(components.MarkerBorder, func() {
			components.MarkerContent("A border marker for row boundaries.")
		})
	})
}

func Status() {
	stack(32, func() {
		components.MarkerWith(components.MarkerProps{Status: true}, func() {
			components.Spinner()
			components.MarkerContent("Compacting conversation")
		})
		components.MarkerWith(components.MarkerProps{Variant: components.MarkerSeparator, Status: true}, func() {
			components.Spinner()
			components.MarkerContent("Running tests")
		})
	})
}

func Shimmer() {
	stack(32, func() {
		components.MarkerWith(components.MarkerProps{Status: true}, func() {
			components.MarkerContentWith("Thinking...", components.MarkerContentProps{Shimmer: true})
		})
		components.MarkerWith(components.MarkerProps{Variant: components.MarkerSeparator, Status: true}, func() {
			components.MarkerContentWith("Reading 4 files", components.MarkerContentProps{Shimmer: true})
		})
	})
}

func Separator() {
	stack(32, func() {
		for _, t := range []string{"Today", "Worked for 42s", "Conversation compacted"} {
			components.Marker(components.MarkerSeparator, func() {
				components.MarkerContent(t)
			})
		}
	})
}

func Border() {
	stack(12, func() {
		components.Marker(components.MarkerBorder, func() {
			components.MarkerIcon(gitBranch)
			components.MarkerContent("Switched to release-candidate")
		})
		components.Marker(components.MarkerBorder, func() {
			components.MarkerIcon(search)
			components.MarkerContent("Reviewed 8 related files")
		})
		components.Marker(components.MarkerBorder, func() {
			components.MarkerIcon(fileText)
			components.MarkerContent("Opened implementation notes")
		})
	})
}

func Icon() {
	stack(48, func() {
		components.Marker(components.MarkerDefault, func() {
			components.MarkerIcon(gitBranch)
			components.MarkerContent("Switched to a new branch")
		})
		components.Marker(components.MarkerSeparator, func() {
			components.MarkerIcon(search)
			components.MarkerContent("Explored 4 files")
		})
		components.MarkerWith(components.MarkerProps{Column: true}, func() {
			components.MarkerIcon(bookCheck)
			components.MarkerContent("Syncing completed")
		})
	})
}

func LinkButton() {
	stack(32, func() {
		components.MarkerWith(components.MarkerProps{Href: "#links-and-buttons"}, func() {
			components.MarkerIcon(gitBranch)
			components.MarkerContent("View the pull request")
		})
		revert := components.MarkerWith(components.MarkerProps{Button: true}, func() {
			components.MarkerIcon(rotateCcw)
			components.MarkerContent("Revert this change")
		})
		revert.OnClick(func() {
			components.ToastShow("You clicked the revert button", "")
		})
		components.ToastHost()
	})
}
