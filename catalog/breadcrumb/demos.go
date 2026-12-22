package breadcrumb

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	dot         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/></svg>`))
	chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	dots        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
)

var (
	demoOpen = ui.NewSignal(false)
	dropOpen = ui.NewSignal(false)
	rtlOpen  = ui.NewSignal(false)
)

func menuItems(open *ui.Signal[bool], docs, themes, github string) {
	components.DropdownMenuItem(docs, components.DropdownMenuItemProps{}).OnClick(func() { open.Set(false) })
	components.DropdownMenuItem(themes, components.DropdownMenuItemProps{}).OnClick(func() { open.Set(false) })
	components.DropdownMenuItem(github, components.DropdownMenuItemProps{}).OnClick(func() { open.Set(false) })
}

// ellipsisTrigger is the ghost icon-sm button of the hero, opening the menu.
func ellipsisTrigger() {
	tk := theme.TokensOf()
	trigger := ui.ButtonBase().Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.Radius(8), s.Cursor(s.CursorPointer), s.Background(s.Transparent),
		s.Hover(s.Background(tk.Muted))).FocusRing(false).
		Label("Toggle menu")
	trigger.Children(func() {
		ui.Icon(dots).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
	})
	components.DropdownMenu(trigger, demoOpen, components.DropdownMenuProps{}, func() {
		menuItems(demoOpen, "Documentation", "Themes", "GitHub")
	})
}

// componentsTrigger is the "Components" row with a chevron, opening the menu.
func componentsTrigger(open *ui.Signal[bool], label string) {
	tk := theme.TokensOf()
	trigger := ui.ButtonBase().Style(s.Height(20), s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Transparent), s.Padding(0)).FocusRing(false).Group()

	trigger.Children(func() {
		txt := ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground), s.GroupHover(s.TextColor(tk.Foreground)))
		_ = txt
		ui.Icon(chevronDown).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
	components.DropdownMenu(trigger, open, components.DropdownMenuProps{}, func() {
		menuItems(open, "Documentation", "Themes", "GitHub")
	})
}

// Demo is the docs hero: home, a collapsed dropdown, components and the page.
func Demo() {
	components.Breadcrumb(components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Content: func() { ellipsisTrigger() }},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Basic() {
	components.Breadcrumb(components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Separator() {
	components.Breadcrumb(components.BreadcrumbProps{
		Items: []components.BreadcrumbItem{
			{Label: "Home", Link: true},
			{Label: "Components", Link: true},
			{Label: "Breadcrumb"},
		},
		Separator: dot,
	})
}

func Dropdown() {
	components.Breadcrumb(components.BreadcrumbProps{
		Items: []components.BreadcrumbItem{
			{Label: "Home", Link: true},
			{Content: func() { componentsTrigger(dropOpen, "Components") }},
			{Label: "Breadcrumb"},
		},
		Separator: dot,
	})
}

func Collapsed() {
	components.Breadcrumb(components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Ellipsis: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Link() {
	components.Breadcrumb(components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true, Href: "#link-component"},
		{Label: "Components", Link: true, Href: "#link-component"},
		{Label: "Breadcrumb"},
	}})
}

// RTL lays the dropdown trail right to left, in Arabic with dot separators.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		components.Breadcrumb(components.BreadcrumbProps{
			Items: []components.BreadcrumbItem{
				{Label: "الرئيسية", Link: true},
				{Content: func() {
					tk := theme.TokensOf()
					trigger := ui.ButtonBase().Style(s.Height(20), s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Transparent), s.Padding(0)).FocusRing(false).Group()

					trigger.Children(func() {
						txt := ui.Text("المكونات").Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground), s.GroupHover(s.TextColor(tk.Foreground)))
						_ = txt
						ui.Icon(chevronDown).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
					})
					components.DropdownMenu(trigger, rtlOpen, components.DropdownMenuProps{}, func() {
						menuItems(rtlOpen, "التوثيق", "السمات", "جيت هاب")
					})
				}},
				{Label: "مسار التنقل"},
			},
			Separator: dot,
		})
	})
}
