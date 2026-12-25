package navigationmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/viewport"
)

var (
	gettingStarted, componentMenu, withIcon = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	viewportWidth                           = viewport.Width
)

var (
	alert  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>`))
	dashed = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 2a10 10 0 0 1 7.1 2.9M22 12a10 10 0 0 1-2.9 7.1M12 22a10 10 0 0 1-7.1-2.9M2 12a10 10 0 0 1 2.9-7.1"/></svg>`))
	check  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))
)

type demoLink struct {
	title, description, href string
}

var componentLinks = []demoLink{
	{"Alert Dialog", "A modal dialog that interrupts the user with important content and expects a response.", "/docs/primitives/alert-dialog"},
	{"Hover Card", "For sighted users to preview content available behind a link.", "/docs/primitives/hover-card"},
	{"Progress", "Displays an indicator showing the completion progress of a task, typically displayed as a progress bar.", "/docs/primitives/progress"},
	{"Scroll-area", "Visually or semantically separates content.", "/docs/primitives/scroll-area"},
	{"Tabs", "A set of layered sections of content—known as tab panels—that are displayed one at a time.", "/docs/primitives/tabs"},
	{"Tooltip", "A popup that displays information related to an element when the element receives keyboard focus or the mouse hovers over it.", "/docs/primitives/tooltip"},
}

func link(icon *ui.SVG, item demoLink, open *ui.Signal[bool]) {
	el := components.NavigationMenuLink(icon, item.title, item.description)
	el.OnClick(func() {
		open.Set(false)
		if item.href != "#" {
			ui.Current().OpenURL("https://ui.shadcn.com" + item.href)
		}
	})
}

func Demo() {
	menu(
		[4]string{"Getting started", "Components", "With Icon", "Docs"},
		[]demoLink{
			{"Introduction", "Re-usable components built with Tailwind CSS.", "/docs"},
			{"Installation", "How to install dependencies and structure your app.", "/docs/installation"},
			{"Typography", "Styles for headings, paragraphs, lists...etc", "/docs/primitives/typography"},
		},
		componentLinks, [3]string{"Backlog", "To Do", "Done"},
		gettingStarted, componentMenu, withIcon)
}

func menu(labels [4]string, starting, entries []demoLink, icons [3]string, startOpen, componentsOpen, iconsOpen *ui.Signal[bool]) {
	readViewportWidth := viewportWidth()
	ui.Dynamic(func() {
		width := readViewportWidth()
		canvasWidth := ui.Current().Size().Get().Width
		startWidth := min(float32(384), max(float32(0), canvasWidth-16))
		componentWidth := float32(500)
		if width >= 1024 {
			componentWidth = 600
		}
		componentWidth = min(componentWidth, max(float32(0), canvasWidth-8))
		if width < 768 && componentsOpen.Peek() {
			componentsOpen.Set(false)
		}
		items := []components.NavigationMenuItem{
			{Label: labels[0], Open: startOpen, Panel: func() {
				ui.Column().Style(s.Width(startWidth)).Children(func() {
					for _, item := range starting {
						link(nil, item, startOpen)
					}
				})
			}},
		}
		if width >= 768 {
			items = append(items, components.NavigationMenuItem{Label: labels[1], Open: componentsOpen, Panel: func() {
				ui.Column().Style(s.Width(componentWidth), s.Gap(8)).Children(func() {
					for i := 0; i < len(entries); i += 2 {
						i := i
						ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
							for _, item := range entries[i : i+2] {
								item := item
								ui.Column().Style(s.Width((componentWidth - 8) / 2)).Children(func() {
									link(nil, item, componentsOpen)
								})
							}
						})
					}
				})
			}})
		}
		items = append(items,
			components.NavigationMenuItem{Label: labels[2], Open: iconsOpen, Panel: func() {
				ui.Column().Style(s.Width(200)).Children(func() {
					link(alert, demoLink{title: icons[0], href: "#"}, iconsOpen)
					link(dashed, demoLink{title: icons[1], href: "#"}, iconsOpen)
					link(check, demoLink{title: icons[2], href: "#"}, iconsOpen)
				})
			}},
			components.NavigationMenuItem{Label: labels[3], OnClick: func() { ui.Current().OpenURL("https://ui.shadcn.com/docs") }},
		)
		components.NavigationMenu(items)
	})
}
