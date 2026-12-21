package command

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	calendarIcon  = svg(`<path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/>`)
	smileIcon     = svg(`<circle cx="12" cy="12" r="10"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><line x1="9" x2="9.01" y1="9" y2="9"/><line x1="15" x2="15.01" y1="9" y2="9"/>`)
	calculatorIco = svg(`<rect width="16" height="20" x="4" y="2" rx="2"/><line x1="8" x2="16" y1="6" y2="6"/><line x1="16" x2="16" y1="14" y2="18"/><path d="M16 10h.01"/><path d="M12 10h.01"/><path d="M8 10h.01"/><path d="M12 14h.01"/><path d="M8 14h.01"/><path d="M12 18h.01"/><path d="M8 18h.01"/>`)
	userIcon      = svg(`<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>`)
	creditCardIco = svg(`<rect width="20" height="14" x="2" y="5" rx="2"/><line x1="2" x2="22" y1="10" y2="10"/>`)
	settingsIcon  = svg(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	homeIcon      = svg(`<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/>`)
	inboxIcon     = svg(`<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`)
	fileTextIcon  = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`)
	folderIcon    = svg(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	plusIcon      = svg(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	folderPlusIco = svg(`<path d="M12 10v6"/><path d="M9 13h6"/><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	copyIcon      = svg(`<rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	scissorsIcon  = svg(`<circle cx="6" cy="6" r="3"/><path d="M8.12 8.12 12 12"/><path d="M20 4 8.12 15.88"/><circle cx="6" cy="18" r="3"/><path d="M14.8 14.8 20 20"/>`)
	pasteIcon     = svg(`<path d="M15 2H9a1 1 0 0 0-1 1v2a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V3a1 1 0 0 0-1-1Z"/><path d="M8 4H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/><path d="M16 4h2a2 2 0 0 1 2 2v2"/>`)
	trashIcon     = svg(`<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
	gridIcon      = svg(`<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>`)
	listIcon      = svg(`<path d="M3 12h.01"/><path d="M3 18h.01"/><path d="M3 6h.01"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M8 6h13"/>`)
	zoomInIcon    = svg(`<circle cx="11" cy="11" r="8"/><line x1="21" x2="16.65" y1="21" y2="16.65"/><line x1="11" x2="11" y1="8" y2="14"/><line x1="8" x2="14" y1="11" y2="11"/>`)
	zoomOutIcon   = svg(`<circle cx="11" cy="11" r="8"/><line x1="21" x2="16.65" y1="21" y2="16.65"/><line x1="8" x2="14" y1="11" y2="11"/>`)
	bellIcon      = svg(`<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>`)
	helpIcon      = svg(`<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>`)
	imageIcon     = svg(`<rect width="18" height="18" x="3" y="3" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>`)
	codeIcon      = svg(`<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>`)
)

func newState() *components.CommandState {
	return &components.CommandState{Highlighted: -1, Chosen: -1}
}

// heroMenu is the docs' hero menu, shared with RTL through the labels.
type labels struct {
	placeholder, empty, suggestions, settings string
	calendar, emoji, calculator               string
	profile, billing, settingsItem            string
}

var enLabels = labels{
	placeholder: "Type a command or search...", empty: "No results found.",
	suggestions: "Suggestions", settings: "Settings",
	calendar: "Calendar", emoji: "Search Emoji", calculator: "Calculator",
	profile: "Profile", billing: "Billing", settingsItem: "Settings",
}

func heroMenu(c *ui.Context, s *components.CommandState, t labels, width float32) {
	components.Command(c, s, components.CommandProps{Placeholder: t.placeholder, Width: width}, func() {
		components.CommandEmpty(c, t.empty)
		components.CommandGroup(c, t.suggestions, func() {
			components.CommandItem(c, t.calendar, components.CommandItemProps{Icon: calendarIcon})
			components.CommandItem(c, t.emoji, components.CommandItemProps{Icon: smileIcon})
			components.CommandItem(c, t.calculator, components.CommandItemProps{Icon: calculatorIco, Disabled: true})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, t.settings, func() {
			components.CommandItem(c, t.profile, components.CommandItemProps{Icon: userIcon, Shortcut: "⌘P"})
			components.CommandItem(c, t.billing, components.CommandItemProps{Icon: creditCardIco, Shortcut: "⌘B"})
			components.CommandItem(c, t.settingsItem, components.CommandItemProps{Icon: settingsIcon, Shortcut: "⌘S"})
		})
	})
}

var demoState = newState()

// Demo is the inline palette: Suggestions and Settings, Calculator disabled.
func Demo(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() {
		heroMenu(c, demoState, enLabels, 384)
	})
}

// openButton is the outline trigger the dialog demos share.
func openButton(c *ui.Context, open *bool) {
	if components.Button(c, "Open Menu", components.ButtonProps{
		Variant: components.ButtonOutline, Title: "Open menu",
	}).Clicked() {
		*open = true
	}
}

var (
	basicOpen  bool
	basicState = newState()
)

// Basic is the simple menu in a dialog.
func Basic(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() { openButton(c, &basicOpen) })
	components.CommandDialog(c, &basicOpen, basicState, components.CommandProps{
		Placeholder: enLabels.placeholder, Width: 448,
	}, func() {
		components.CommandEmpty(c, enLabels.empty)
		components.CommandGroup(c, enLabels.suggestions, func() {
			components.CommandItem(c, enLabels.calendar, components.CommandItemProps{})
			components.CommandItem(c, enLabels.emoji, components.CommandItemProps{})
			components.CommandItem(c, enLabels.calculator, components.CommandItemProps{})
		})
	})
	if basicState.Chosen >= 0 {
		basicState.Chosen = -1
		basicOpen = false
	}
}

var (
	shortcutsOpen  bool
	shortcutsState = newState()
)

// Shortcuts lists the Settings items with their key hints.
func Shortcuts(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() { openButton(c, &shortcutsOpen) })
	components.CommandDialog(c, &shortcutsOpen, shortcutsState, components.CommandProps{
		Placeholder: enLabels.placeholder, Width: 448,
	}, func() {
		components.CommandEmpty(c, enLabels.empty)
		components.CommandGroup(c, enLabels.settings, func() {
			components.CommandItem(c, enLabels.profile, components.CommandItemProps{Icon: userIcon, Shortcut: "⌘P"})
			components.CommandItem(c, enLabels.billing, components.CommandItemProps{Icon: creditCardIco, Shortcut: "⌘B"})
			components.CommandItem(c, enLabels.settingsItem, components.CommandItemProps{Icon: settingsIcon, Shortcut: "⌘S"})
		})
	})
	if shortcutsState.Chosen >= 0 {
		shortcutsState.Chosen = -1
		shortcutsOpen = false
	}
}

var (
	groupsOpen  bool
	groupsState = newState()
)

// Groups is the full menu with icons and a separator, in a dialog.
func Groups(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() { openButton(c, &groupsOpen) })
	components.CommandDialog(c, &groupsOpen, groupsState, components.CommandProps{
		Placeholder: enLabels.placeholder, Width: 448,
	}, func() {
		components.CommandEmpty(c, enLabels.empty)
		components.CommandGroup(c, enLabels.suggestions, func() {
			components.CommandItem(c, enLabels.calendar, components.CommandItemProps{Icon: calendarIcon})
			components.CommandItem(c, enLabels.emoji, components.CommandItemProps{Icon: smileIcon})
			components.CommandItem(c, enLabels.calculator, components.CommandItemProps{Icon: calculatorIco})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, enLabels.settings, func() {
			components.CommandItem(c, enLabels.profile, components.CommandItemProps{Icon: userIcon, Shortcut: "⌘P"})
			components.CommandItem(c, enLabels.billing, components.CommandItemProps{Icon: creditCardIco, Shortcut: "⌘B"})
			components.CommandItem(c, enLabels.settingsItem, components.CommandItemProps{Icon: settingsIcon, Shortcut: "⌘S"})
		})
	})
	if groupsState.Chosen >= 0 {
		groupsState.Chosen = -1
		groupsOpen = false
	}
}

var (
	scrollOpen  bool
	scrollState = newState()
)

// Scrollable is the long menu of five groups; the list scrolls past max-h-72.
func Scrollable(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() { openButton(c, &scrollOpen) })
	components.CommandDialog(c, &scrollOpen, scrollState, components.CommandProps{
		Placeholder: enLabels.placeholder, Width: 448,
	}, func() {
		components.CommandEmpty(c, enLabels.empty)
		components.CommandGroup(c, "Navigation", func() {
			components.CommandItem(c, "Home", components.CommandItemProps{Icon: homeIcon, Shortcut: "⌘H"})
			components.CommandItem(c, "Inbox", components.CommandItemProps{Icon: inboxIcon, Shortcut: "⌘I"})
			components.CommandItem(c, "Documents", components.CommandItemProps{Icon: fileTextIcon, Shortcut: "⌘D"})
			components.CommandItem(c, "Folders", components.CommandItemProps{Icon: folderIcon, Shortcut: "⌘F"})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, "Actions", func() {
			components.CommandItem(c, "New File", components.CommandItemProps{Icon: plusIcon, Shortcut: "⌘N"})
			components.CommandItem(c, "New Folder", components.CommandItemProps{Icon: folderPlusIco, Shortcut: "⇧⌘N"})
			components.CommandItem(c, "Copy", components.CommandItemProps{Icon: copyIcon, Shortcut: "⌘C"})
			components.CommandItem(c, "Cut", components.CommandItemProps{Icon: scissorsIcon, Shortcut: "⌘X"})
			components.CommandItem(c, "Paste", components.CommandItemProps{Icon: pasteIcon, Shortcut: "⌘V"})
			components.CommandItem(c, "Delete", components.CommandItemProps{Icon: trashIcon, Shortcut: "⌫"})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, "View", func() {
			components.CommandItem(c, "Grid View", components.CommandItemProps{Icon: gridIcon})
			components.CommandItem(c, "List View", components.CommandItemProps{Icon: listIcon})
			components.CommandItem(c, "Zoom In", components.CommandItemProps{Icon: zoomInIcon, Shortcut: "⌘+"})
			components.CommandItem(c, "Zoom Out", components.CommandItemProps{Icon: zoomOutIcon, Shortcut: "⌘-"})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, "Account", func() {
			components.CommandItem(c, "Profile", components.CommandItemProps{Icon: userIcon, Shortcut: "⌘P"})
			components.CommandItem(c, "Billing", components.CommandItemProps{Icon: creditCardIco, Shortcut: "⌘B"})
			components.CommandItem(c, "Settings", components.CommandItemProps{Icon: settingsIcon, Shortcut: "⌘S"})
			components.CommandItem(c, "Notifications", components.CommandItemProps{Icon: bellIcon})
			components.CommandItem(c, "Help & Support", components.CommandItemProps{Icon: helpIcon})
		})
		components.CommandSeparator(c)
		components.CommandGroup(c, "Tools", func() {
			components.CommandItem(c, "Calculator", components.CommandItemProps{Icon: calculatorIco})
			components.CommandItem(c, "Calendar", components.CommandItemProps{Icon: calendarIcon})
			components.CommandItem(c, "Image Editor", components.CommandItemProps{Icon: imageIcon})
			components.CommandItem(c, "Code Editor", components.CommandItemProps{Icon: codeIcon})
		})
	})
	if scrollState.Chosen >= 0 {
		scrollState.Chosen = -1
		scrollOpen = false
	}
}

var rtlState = newState()

var arLabels = labels{
	placeholder: "اكتب أمرًا أو ابحث...", empty: "لم يتم العثور على نتائج.",
	suggestions: "اقتراحات", settings: "الإعدادات",
	calendar: "التقويم", emoji: "البحث عن الرموز التعبيرية", calculator: "الآلة الحاسبة",
	profile: "الملف الشخصي", billing: "الفواتير", settingsItem: "الإعدادات",
}

// RTL lays the palette out right to left with Arabic labels.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Fill().Center().Children(func() {
			heroMenu(c, rtlState, arLabels, 384)
		})
	})
}
