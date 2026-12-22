package navigationmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	gettingStarted, componentMenu, withIcon bool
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

func link(c *ui.Context, icon *ui.SVG, item demoLink, open *bool) {
	if _, clicked := components.NavigationMenuLink(c, icon, item.title, item.description); clicked {
		*open = false
		if item.href != "#" {
			c.OpenURL("https://ui.shadcn.com" + item.href)
		}
	}
}

func Demo(c *ui.Context) {
	menu(c,
		[4]string{"Getting started", "Components", "With Icon", "Docs"},
		[]demoLink{
			{"Introduction", "Re-usable components built with Tailwind CSS.", "/docs"},
			{"Installation", "How to install dependencies and structure your app.", "/docs/installation"},
			{"Typography", "Styles for headings, paragraphs, lists...etc", "/docs/primitives/typography"},
		},
		componentLinks, [3]string{"Backlog", "To Do", "Done"},
		&gettingStarted, &componentMenu, &withIcon)
}

func menu(c *ui.Context, labels [4]string, starting, entries []demoLink, icons [3]string, startOpen, componentsOpen, iconsOpen *bool) {
	if _, chosen := components.NavigationMenu(c, []components.NavigationMenuItem{
		{Label: labels[0], Open: startOpen, Panel: func() {
			ui.Column(c).Width(384).Children(func() {
				for _, item := range starting {
					link(c, nil, item, startOpen)
				}
			})
		}},
		{Label: labels[1], Open: componentsOpen, Panel: func() {
			ui.Column(c).Width(500).Gap(8).Children(func() {
				for i := 0; i < len(entries); i += 2 {
					i := i
					ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
						for _, item := range entries[i : i+2] {
							item := item
							ui.Column(c).Width(246).Children(func() {
								link(c, nil, item, componentsOpen)
							})
						}
					})
				}
			})
		}},
		{Label: labels[2], Open: iconsOpen, Panel: func() {
			ui.Column(c).Width(200).Children(func() {
				link(c, alert, demoLink{title: icons[0], href: "#"}, iconsOpen)
				link(c, dashed, demoLink{title: icons[1], href: "#"}, iconsOpen)
				link(c, check, demoLink{title: icons[2], href: "#"}, iconsOpen)
			})
		}},
		{Label: labels[3]},
	}); chosen >= 0 {
		c.OpenURL("https://ui.shadcn.com/docs")
	}
}
