package breadcrumb

import (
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
	demoOpen bool
	dropOpen bool
	rtlOpen  bool
)

func menuItems(c *ui.Context, open *bool, docs, themes, github string) {
	if _, picked := components.DropdownMenuItem(c, docs, components.DropdownMenuItemProps{}); picked {
		*open = false
	}
	if _, picked := components.DropdownMenuItem(c, themes, components.DropdownMenuItemProps{}); picked {
		*open = false
	}
	if _, picked := components.DropdownMenuItem(c, github, components.DropdownMenuItemProps{}); picked {
		*open = false
	}
}

// ellipsisTrigger is the ghost icon-sm button of the hero, opening the menu.
func ellipsisTrigger(c *ui.Context) {
	tk := theme.TokensOf(c)
	trigger := ui.ButtonBase(c).Size(28, 28).Center().Radius(8).
		FocusRing(false).Cursor(ui.CursorPointer).Background(ui.Transparent).
		Label("Toggle menu")
	if trigger.Hovered() {
		trigger.Background(tk.Muted)
	}
	trigger.Children(func() {
		ui.Icon(c, dots).FontSize(16).TextColor(tk.MutedForeground)
	})
	components.DropdownMenu(c, trigger, &demoOpen, components.DropdownMenuProps{}, func() {
		menuItems(c, &demoOpen, "Documentation", "Themes", "GitHub")
	})
}

// componentsTrigger is the "Components" row with a chevron, opening the menu.
func componentsTrigger(c *ui.Context, open *bool, label string) {
	tk := theme.TokensOf(c)
	trigger := ui.ButtonBase(c).Height(20).Gap(4).Center().FocusRing(false).
		Cursor(ui.CursorPointer).Background(ui.Transparent).Padding(0)
	trigger.Children(func() {
		txt := ui.Text(c, label).SingleLine().FontSize(14).TextColor(tk.MutedForeground)
		if trigger.Hovered() {
			txt.TextColor(tk.Foreground)
		}
		ui.Icon(c, chevronDown).FontSize(14).TextColor(tk.MutedForeground)
	})
	components.DropdownMenu(c, trigger, open, components.DropdownMenuProps{}, func() {
		menuItems(c, open, "Documentation", "Themes", "GitHub")
	})
}

// Demo is the docs hero: home, a collapsed dropdown, components and the page.
func Demo(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Content: func() { ellipsisTrigger(c) }},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Basic(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Separator(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{
		Items: []components.BreadcrumbItem{
			{Label: "Home", Link: true},
			{Label: "Components", Link: true},
			{Label: "Breadcrumb"},
		},
		Separator: dot,
	})
}

func Dropdown(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{
		Items: []components.BreadcrumbItem{
			{Label: "Home", Link: true},
			{Content: func() { componentsTrigger(c, &dropOpen, "Components") }},
			{Label: "Breadcrumb"},
		},
		Separator: dot,
	})
}

func Collapsed(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Ellipsis: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}})
}

func Link(c *ui.Context) {
	components.Breadcrumb(c, components.BreadcrumbProps{Items: []components.BreadcrumbItem{
		{Label: "Home", Link: true, Href: "#link-component"},
		{Label: "Components", Link: true, Href: "#link-component"},
		{Label: "Breadcrumb"},
	}})
}

// RTL lays the dropdown trail right to left, in Arabic with dot separators.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		components.Breadcrumb(c, components.BreadcrumbProps{
			Items: []components.BreadcrumbItem{
				{Label: "الرئيسية", Link: true},
				{Content: func() {
					tk := theme.TokensOf(c)
					trigger := ui.ButtonBase(c).Height(20).Gap(4).Center().FocusRing(false).
						Cursor(ui.CursorPointer).Background(ui.Transparent).Padding(0)
					trigger.Children(func() {
						txt := ui.Text(c, "المكونات").SingleLine().FontSize(14).TextColor(tk.MutedForeground)
						if trigger.Hovered() {
							txt.TextColor(tk.Foreground)
						}
						ui.Icon(c, chevronDown).FontSize(14).TextColor(tk.MutedForeground)
					})
					components.DropdownMenu(c, trigger, &rtlOpen, components.DropdownMenuProps{}, func() {
						menuItems(c, &rtlOpen, "التوثيق", "السمات", "جيت هاب")
					})
				}},
				{Label: "مسار التنقل"},
			},
			Separator: dot,
		})
	})
}