package menubar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	fileIcon     = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	folderIcon   = svg(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	saveIcon     = svg(`<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>`)
	settingsIcon = svg(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	helpIcon     = svg(`<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>`)
	trashIcon    = svg(`<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
)

// per-demo state
var (
	dFile, dEdit, dView, dProfiles = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	dShare, dFind                  = ui.NewSignal(false), ui.NewSignal(false)
	dBookmarks                     = ui.NewSignal(false)
	dFullURLs                      = ui.NewSignal(true)
	dProfile                       = ui.NewSignal("Benoit")

	cView, cFormat    = ui.NewSignal(false), ui.NewSignal(false)
	cBookmarks        = ui.NewSignal(false)
	cURLs             = ui.NewSignal(true)
	cStrike           = ui.NewSignal(true)
	cCode, cSuper     = ui.NewSignal(false), ui.NewSignal(false)
	rProfiles, rTheme = ui.NewSignal(false), ui.NewSignal(false)
	rUser             = ui.NewSignal("Benoit")
	rAppearance       = ui.NewSignal("System")
	sFile, sEdit      = ui.NewSignal(false), ui.NewSignal(false)
	sShare, sFind     = ui.NewSignal(false), ui.NewSignal(false)
	iFile, iMore      = ui.NewSignal(false), ui.NewSignal(false)
	tFile, tEdit      = ui.NewSignal(false), ui.NewSignal(false)
	tView, tProfiles  = ui.NewSignal(false), ui.NewSignal(false)
	tShare, tFind     = ui.NewSignal(false), ui.NewSignal(false)

	tBookmarks = ui.NewSignal(false)
	tFullURLs  = ui.NewSignal(true)
	tProfile   = ui.NewSignal("Benoit")
	tLanguage  = ui.NewSignal("Arabic (العربية)")
)

// lift holds the bar high in the preview so its panel opens fully below it.
func lift(content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 0, 240, 0), s.Align(s.Center), s.Justify(s.Center)).Children(content)
}

// closeAll closes every flag after a choice, as picking an item dismisses
// the bar.
func closeAll(flags ...*ui.Signal[bool]) func() {
	return func() {
		for _, f := range flags {
			if f != nil {
				f.Set(false)
			}
		}
	}
}

func item(label string, props components.MenubarItemProps, close ...*ui.Signal[bool]) ui.Element {
	e := components.MenubarItem(label, props)
	if len(close) > 0 {
		e.OnClick(closeAll(close...))
	}
	return e
}

func checkItem(label string, on *ui.Signal[bool]) ui.Element {
	return components.MenubarCheckItem(label, func() bool { return on.Get() }).OnClick(func() {
		on.Set(!on.Peek())
	})
}

func radioItem(label string, on *ui.Signal[string], value string, close *ui.Signal[bool]) ui.Element {
	return components.MenubarRadioItem(label, func() bool { return on.Get() == value }, components.MenubarItemProps{}).OnClick(func() {
		on.Set(value)
		if close != nil {
			close.Set(false)
		}
	})
}

func Demo() {
	lift(func() {
		components.MenubarWidth(288, []components.MenubarMenu{
			{Title: "File", Open: dFile, Content: func() {
				item("New Tab", components.MenubarItemProps{Shortcut: "⌘T"}, dFile)
				item("New Window", components.MenubarItemProps{Shortcut: "⌘N"}, dFile)
				components.MenubarItem("New Incognito Window", components.MenubarItemProps{Disabled: true})
				components.MenubarSeparator()
				components.MenubarSubMenu("Share", dShare, func() {
					item("Email link", components.MenubarItemProps{}, dFile, dShare)
					item("Messages", components.MenubarItemProps{}, dFile, dShare)
					item("Notes", components.MenubarItemProps{}, dFile, dShare)
				})
				components.MenubarSeparator()
				item("Print...", components.MenubarItemProps{Shortcut: "⌘P"}, dFile)
			}},
			{Title: "Edit", Open: dEdit, Content: func() {
				item("Undo", components.MenubarItemProps{Shortcut: "⌘Z"}, dEdit)
				item("Redo", components.MenubarItemProps{Shortcut: "⇧⌘Z"}, dEdit)
				components.MenubarSeparator()
				components.MenubarSubMenu("Find", dFind, func() {
					item("Search the web", components.MenubarItemProps{}, dEdit, dFind)
					components.MenubarSeparator()
					item("Find...", components.MenubarItemProps{}, dEdit, dFind)
					item("Find Next", components.MenubarItemProps{}, dEdit, dFind)
					item("Find Previous", components.MenubarItemProps{}, dEdit, dFind)
				})
				components.MenubarSeparator()
				item("Cut", components.MenubarItemProps{}, dEdit)
				item("Copy", components.MenubarItemProps{}, dEdit)
				item("Paste", components.MenubarItemProps{}, dEdit)
			}},
			{Title: "View", Open: dView, Width: 176, Content: func() {
				checkItem("Bookmarks Bar", dBookmarks)
				checkItem("Full URLs", dFullURLs)
				components.MenubarSeparator()
				item("Reload", components.MenubarItemProps{Shortcut: "⌘R", Inset: true}, dView)
				components.MenubarItem("Force Reload", components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
				components.MenubarSeparator()
				item("Toggle Fullscreen", components.MenubarItemProps{Inset: true}, dView)
				components.MenubarSeparator()
				item("Hide Sidebar", components.MenubarItemProps{Inset: true}, dView)
			}},
			{Title: "Profiles", Open: dProfiles, Content: func() {
				for _, p := range []string{"Andy", "Benoit", "Luis"} {
					radioItem(p, dProfile, p, dProfiles)
				}
				components.MenubarSeparator()
				item("Edit...", components.MenubarItemProps{Inset: true}, dProfiles)
				components.MenubarSeparator()
				item("Add Profile...", components.MenubarItemProps{Inset: true}, dProfiles)
			}},
		})
	})
}

func Checkbox() {
	lift(func() {
		components.MenubarWidth(288, []components.MenubarMenu{
			{Title: "View", Open: cView, Width: 256, Content: func() {
				checkItem("Always Show Bookmarks Bar", cBookmarks)
				checkItem("Always Show Full URLs", cURLs)
				components.MenubarSeparator()
				item("Reload", components.MenubarItemProps{Shortcut: "⌘R", Inset: true}, cView)
				components.MenubarItem("Force Reload", components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
			}},
			{Title: "Format", Open: cFormat, Content: func() {
				checkItem("Strikethrough", cStrike)
				checkItem("Code", cCode)
				checkItem("Superscript", cSuper)
			}},
		})
	})
}

func Radio() {
	lift(func() {
		components.MenubarWidth(288, []components.MenubarMenu{
			{Title: "Profiles", Open: rProfiles, Content: func() {
				for _, p := range []string{"Andy", "Benoit", "Luis"} {
					radioItem(p, rUser, p, rProfiles)
				}
				components.MenubarSeparator()
				item("Edit...", components.MenubarItemProps{Inset: true}, rProfiles)
				item("Add Profile...", components.MenubarItemProps{Inset: true}, rProfiles)
			}},
			{Title: "Theme", Open: rTheme, Content: func() {
				for _, t := range []string{"Light", "Dark", "System"} {
					radioItem(t, rAppearance, t, rTheme)
				}
			}},
		})
	})
}

func Submenu() {
	lift(func() {
		components.MenubarWidth(288, []components.MenubarMenu{
			{Title: "File", Open: sFile, Content: func() {
				components.MenubarSubMenu("Share", sShare, func() {
					item("Email link", components.MenubarItemProps{}, sFile, sShare)
					item("Messages", components.MenubarItemProps{}, sFile, sShare)
					item("Notes", components.MenubarItemProps{}, sFile, sShare)
				})
				components.MenubarSeparator()
				item("Print...", components.MenubarItemProps{Shortcut: "⌘P"}, sFile)
			}},
			{Title: "Edit", Open: sEdit, Content: func() {
				item("Undo", components.MenubarItemProps{Shortcut: "⌘Z"}, sEdit)
				item("Redo", components.MenubarItemProps{Shortcut: "⇧⌘Z"}, sEdit)
				components.MenubarSeparator()
				components.MenubarSubMenu("Find", sFind, func() {
					item("Find...", components.MenubarItemProps{}, sEdit, sFind)
					item("Find Next", components.MenubarItemProps{}, sEdit, sFind)
					item("Find Previous", components.MenubarItemProps{}, sEdit, sFind)
				})
				components.MenubarSeparator()
				item("Cut", components.MenubarItemProps{}, sEdit)
				item("Copy", components.MenubarItemProps{}, sEdit)
				item("Paste", components.MenubarItemProps{}, sEdit)
			}},
		})
	})
}

func Icons() {
	lift(func() {
		components.MenubarWidth(288, []components.MenubarMenu{
			{Title: "File", Open: iFile, Content: func() {
				item("New File", components.MenubarItemProps{Icon: fileIcon, Shortcut: "⌘N"}, iFile)
				item("Open Folder", components.MenubarItemProps{Icon: folderIcon}, iFile)
				components.MenubarSeparator()
				item("Save", components.MenubarItemProps{Icon: saveIcon, Shortcut: "⌘S"}, iFile)
			}},
			{Title: "More", Open: iMore, Content: func() {
				item("Settings", components.MenubarItemProps{Icon: settingsIcon}, iMore)
				item("Help", components.MenubarItemProps{Icon: helpIcon}, iMore)
				components.MenubarSeparator()
				item("Delete", components.MenubarItemProps{Icon: trashIcon, Destructive: true}, iMore)
			}},
		})
	})
}

func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(tLanguage, components.SelectProps{
				Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
				Width:   144, Title: "Language",
			})
		})
		ui.Dynamic(func() {
			language := tLanguage.Get()
			text := rtlTranslations[language]
			dir := components.DirectionRightToLeft
			if language == "English" {
				dir = components.DirectionLeftToRight
			}
			components.DirectionProvider(dir, func() {
				lift(func() {
					components.MenubarWidth(288, []components.MenubarMenu{
						{Title: text["file"], Open: tFile, Content: func() {
							item(text["newTab"], components.MenubarItemProps{Shortcut: "⌘T"}, tFile)
							item(text["newWindow"], components.MenubarItemProps{Shortcut: "⌘N"}, tFile)
							components.MenubarItem(text["incognito"], components.MenubarItemProps{Disabled: true})
							components.MenubarSeparator()
							components.MenubarSubMenu(text["share"], tShare, func() {
								item(text["email"], components.MenubarItemProps{}, tFile, tShare)
								item(text["messages"], components.MenubarItemProps{}, tFile, tShare)
								item(text["notes"], components.MenubarItemProps{}, tFile, tShare)
							})
							components.MenubarSeparator()
							item(text["print"], components.MenubarItemProps{Shortcut: "⌘P"}, tFile)
						}},
						{Title: text["edit"], Open: tEdit, Content: func() {
							item(text["undo"], components.MenubarItemProps{Shortcut: "⌘Z"}, tEdit)
							item(text["redo"], components.MenubarItemProps{Shortcut: "⇧⌘Z"}, tEdit)
							components.MenubarSeparator()
							components.MenubarSubMenu(text["find"], tFind, func() {
								item(text["search"], components.MenubarItemProps{}, tEdit, tFind)
								components.MenubarSeparator()
								item(text["findItem"], components.MenubarItemProps{}, tEdit, tFind)
								item(text["next"], components.MenubarItemProps{}, tEdit, tFind)
								item(text["previous"], components.MenubarItemProps{}, tEdit, tFind)
							})
							components.MenubarSeparator()
							item(text["cut"], components.MenubarItemProps{}, tEdit)
							item(text["copy"], components.MenubarItemProps{}, tEdit)
							item(text["paste"], components.MenubarItemProps{}, tEdit)
						}},
						{Title: text["view"], Open: tView, Width: 200, Content: func() {
							checkItem(text["bookmarks"], tBookmarks)
							checkItem(text["urls"], tFullURLs)
							components.MenubarSeparator()
							item(text["reload"], components.MenubarItemProps{Shortcut: "⌘R", Inset: true}, tView)
							components.MenubarItem(text["force"], components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
							components.MenubarSeparator()
							item(text["fullscreen"], components.MenubarItemProps{Inset: true}, tView)
							components.MenubarSeparator()
							item(text["sidebar"], components.MenubarItemProps{Inset: true}, tView)
						}},
						{Title: text["profiles"], Open: tProfiles, Content: func() {
							for _, p := range []string{"Andy", "Benoit", "Luis"} {
								radioItem(p, tProfile, p, tProfiles)
							}
							components.MenubarSeparator()
							item(text["editProfile"], components.MenubarItemProps{Inset: true}, tProfiles)
							components.MenubarSeparator()
							item(text["addProfile"], components.MenubarItemProps{Inset: true}, tProfiles)
						}},
					})
				})
			}).Style(s.Width(s.Fill), s.Grow(1))
		})
	})
}
