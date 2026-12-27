package aielements

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/theme"
)

// composerTextarea is the borderless text area inside an InputGroup, sending
// on plain Enter while Shift+Enter breaks the line. A positive pad gives it
// uniform padding (p-3); zero keeps the field's 8/10 padding.
func composerTextarea(text *ui.Signal[string], placeholder, label string, minHeight, pad float32, onEnter func()) ui.Element {
	tk := theme.TokensOf()
	ta := ui.TextAreaBase(text)
	ta.Lines(3, 1<<20)
	ta.Placeholder(placeholder)
	ta.OnTextKey(func(k ui.TextKey) bool {
		if k.Key == ui.KeyEnter && k.Mods == 0 {
			if onEnter != nil {
				onEnter()
			}
			return true
		}
		return false
	})
	attrs := []s.Attr{
		s.MinHeight(minHeight), s.Width(s.Fill), s.FontSize(14), s.TextColor(tk.Foreground),
		s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
	}
	if pad > 0 {
		attrs = append(attrs, s.Padding(pad))
	} else {
		attrs = append(attrs, s.Padding(8, 10))
	}
	return ta.Style(attrs...).FocusRing(false).Label(label)
}

// composerGroup wraps InputGroup.Custom with the rhea radius and fill.
func composerGroup(props group.Props, control func() ui.Element) ui.Element {
	props.Radius = 16
	e := group.Custom(props, control)
	return e.Style(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return theme.Over(t.Background, t.Input.Alpha(0.5))
	})))
}

// modelMenu draws the InputGroupButton that opens the provider-grouped model
// list, writing the chosen model ID to selected.
func modelMenu(selected *ui.Signal[string], open *ui.Signal[bool]) {
	ui.Dynamic(func() {
		tk := theme.TokensOf()
		id := selected.Get()
		trigger := components.Button("", components.ButtonProps{
			Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Title: "Model: " + modelName(id),
		})
		trigger.Style(s.Gap(6), s.PaddingX(8), s.FontSize(14), s.Radius(999)).Children(func() {
			ui.Text(modelName(id)).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
			ui.Icon(chevronDown).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
		})
		components.DropdownMenu(trigger, open, components.DropdownMenuProps{Width: 192}, func() {
			for i, provider := range modelProviders {
				if i > 0 {
					components.DropdownMenuSeparator()
				}
				components.DropdownMenuLabel(provider.Name)
				for _, m := range provider.Models {
					m := m
					components.DropdownMenuRadioItem(m.Name, func() bool { return selected.Get() == m.ID }, components.DropdownMenuItemProps{}).OnClick(func() {
						selected.Set(m.ID)
						open.Set(false)
					})
				}
			}
		})
	})
}

// effortMenu draws the InputGroupButton that opens the reasoning effort list.
func effortMenu(selected *ui.Signal[string], open *ui.Signal[bool]) {
	ui.Dynamic(func() {
		tk := theme.TokensOf()
		id := selected.Get()
		trigger := components.Button("", components.ButtonProps{
			Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Title: "Effort: " + effortName(id),
		})
		trigger.Style(s.Gap(6), s.PaddingX(8), s.FontSize(14), s.Radius(999)).Children(func() {
			ui.Text("Effort").Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground))
			ui.Text(effortName(id)).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
			ui.Icon(chevronDown).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
		})
		components.DropdownMenu(trigger, open, components.DropdownMenuProps{Width: 144}, func() {
			components.DropdownMenuLabel("Effort")
			for _, e := range effortOptions {
				e := e
				components.DropdownMenuRadioItem(e.Name, func() bool { return selected.Get() == e.ID }, components.DropdownMenuItemProps{}).OnClick(func() {
					selected.Set(e.ID)
					open.Set(false)
				})
			}
		})
	})
}
