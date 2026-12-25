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

// ellipsisTrigger is the ghost icon-sm button of the hero, opening the menu:
// 28 square rounded-lg, muted dots turning foreground over a muted fill.
func ellipsisTrigger() {
	tk := theme.TokensOf()
	trigger := ui.ButtonBase().Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.Radius(8), s.Cursor(s.CursorPointer), s.Background(s.Transparent),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return t.Muted.Alpha(0.5)
			}
			return t.Muted
		}))),
		s.FocusVisible(s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })})),
	).FocusRing(false).Group().Label("Toggle menu")
	trigger.Children(func() {
		ui.Icon(dots).Style(s.FontSize(16), s.TextColor(tk.MutedForeground), s.GroupHover(s.TextColor(tk.Foreground)))
	})
	components.DropdownMenu(trigger, demoOpen, components.DropdownMenuProps{}, func() {
		menuItems(demoOpen, "Documentation", "Themes", "GitHub")
	})
}

// componentsTrigger is the "Components" row with a chevron, opening the menu:
// a plain button inheriting the list's muted color.
func componentsTrigger(open *ui.Signal[bool], label, docs, themes, github string) {
	tk := theme.TokensOf()
	trigger := ui.ButtonBase().Style(s.Height(20), s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Transparent), s.Padding(0)).FocusRing(false)

	trigger.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground))
		ui.Icon(chevronDown).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
	components.DropdownMenu(trigger, open, components.DropdownMenuProps{}, func() {
		menuItems(open, docs, themes, github)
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
			{Content: func() { componentsTrigger(dropOpen, "Components", "Documentation", "Themes", "GitHub") }},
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
					componentsTrigger(rtlOpen, "المكونات", "التوثيق", "السمات", "جيت هاب")
				}},
				{Label: "مسار التنقل"},
			},
			Separator: dot,
		})
	})
}
