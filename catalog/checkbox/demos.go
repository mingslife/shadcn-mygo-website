package checkbox

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	terms      = ui.NewSignal(false)
	terms2     = ui.NewSignal(true)
	notify     = ui.NewSignal(false)
	card       = ui.NewSignal(false)
	invalidOn  = ui.NewSignal(false)
	basicOn    = ui.NewSignal(false)
	descOn     = ui.NewSignal(true)
	disabledOn = ui.NewSignal(false)
	group      = [4]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)}
)

// fieldGroup stacks fields with gap 20, as the docs' FieldGroup.
func fieldGroup(w float32, content func()) {
	ui.Column().Style(s.Width(w), s.Gap(20)).Children(content)
}

// Demo is the docs' hero: a plain field, one with a description, a disabled
// field and a clickable FieldLabel card.
func Demo() {
	fieldGroup(384, func() {
		components.CheckboxWithLabel(terms, "Accept terms and conditions",
			components.CheckboxProps{Title: "Accept terms"})
		components.CheckboxWith(terms2, components.CheckboxLabelProps{
			Label:       "Accept terms and conditions",
			Description: "By clicking this checkbox, you agree to the terms.",
		}, components.CheckboxProps{Title: "Accept terms with description"})
		components.CheckboxWithLabel(notify, "Enable notifications",
			components.CheckboxProps{Title: "Enable notifications", Disabled: true})
		components.CheckboxWith(card, components.CheckboxLabelProps{
			Label:       "Enable notifications",
			Description: "You can enable or disable notifications at any time.",
			Card:        true,
		}, components.CheckboxProps{Title: "Enable notifications card"})
	})
}

// Invalid rings the box and reds the label, as aria-invalid.
func Invalid() {
	fieldGroup(224, func() {
		components.CheckboxWith(invalidOn, components.CheckboxLabelProps{
			Label: "Accept terms and conditions",
		}, components.CheckboxProps{Title: "Accept terms invalid", Invalid: true})
	})
}

// Basic pairs the box with a label.
func Basic() {
	fieldGroup(224, func() {
		components.CheckboxWithLabel(basicOn, "Accept terms and conditions",
			components.CheckboxProps{Title: "Accept terms basic"})
	})
}

// Description adds muted helper text under the label.
func Description() {
	fieldGroup(288, func() {
		components.CheckboxWith(descOn, components.CheckboxLabelProps{
			Label:       "Accept terms and conditions",
			Description: "By clicking this checkbox, you agree to the terms and conditions.",
		}, components.CheckboxProps{Title: "Accept terms described"})
	})
}

// Disabled fades the field and stops it responding.
func Disabled() {
	fieldGroup(224, func() {
		components.CheckboxWithLabel(disabledOn, "Enable notifications",
			components.CheckboxProps{Title: "Enable notifications disabled", Disabled: true})
	})
}

// Group is the docs' desktop-items list: a legend, a description and four
// normal-weight fields.
func Group() {
	tk := theme.TokensOf()
	items := []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"}
	ui.Column().Style(s.Width(320), s.Gap(16)).Children(func() {
		ui.Text("Show these items on the desktop:").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
		ui.Text("Select the items you want to show on the desktop.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
			for i, item := range items {
				i, item := i, item
				components.CheckboxWith(group[i], components.CheckboxLabelProps{
					Label: item, Normal: true,
				}, components.CheckboxProps{Title: item})
			}
		})
	})
}

var people = [4][3]string{
	{"Sarah Chen", "sarah.chen@example.com", "Admin"},
	{"Marcus Rodriguez", "marcus.rodriguez@example.com", "User"},
	{"Priya Patel", "priya.patel@example.com", "User"},
	{"David Kim", "david.kim@example.com", "Editor"},
}

var picked = [4]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}

// checkCell holds a box in the table's narrow first column: 8 of padding
// as p-2, and no fixed height — the text cells size the row.
func checkCell(checked *ui.Signal[bool], title string) {
	ui.Column().Style(s.Width(48), s.Padding(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		components.Checkbox(checked, components.CheckboxProps{Title: title})
	})
}

// Table selects rows: the header box selects all, and a chosen row fills
// with the muted color.
func Table() {
	tk := theme.TokensOf()
	selectAll := ui.NewSignal(picked[0].Peek() && picked[1].Peek() && picked[2].Peek() && picked[3].Peek())
	// A flip of the header box sets every row; then the box follows the rows.
	ui.Watch(selectAll.Get, func(on, _ bool) {
		for _, p := range picked {
			p.Set(on)
		}
	})
	ui.Effect(func() {
		on := picked[0].Get() && picked[1].Get() && picked[2].Get() && picked[3].Get()
		if selectAll.Peek() != on {
			selectAll.Set(on)
		}
	})

	// Full-bleed with the docs' preview padding (p-4 md:p-8): room around
	// the table, which fills the width left.
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.Background), s.Padding(32)).Children(func() {
		table(tk, selectAll)
	})
}

func table(tk *theme.Tokens, selectAll *ui.Signal[bool]) {
	components.Table(components.TableProps{}, func() {
		components.TableHeader(func() {
			components.TableRow(func() {
				checkCell(selectAll, "Select all")
				components.TableHeaderCell("Name")
				components.TableHeaderCell("Email").Style(s.Grow(2))
				components.TableHeaderCell("Role")
			})
		})
		components.TableBody(func() {
			for i, p := range people {
				i, p := i, p
				components.TableSelectedRow(picked[i], func() {
					checkCell(picked[i], "Select "+p[0])
					ui.Column().Style(s.Padding(8), s.Grow(1)).Children(func() {
						ui.Text(p[0]).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
					})
					components.TableCell(p[1]).Style(s.Grow(2))
					components.TableCell(p[2])
				})
			}
		})
	})
}

// RTL lays the hero out right to left with Arabic labels.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		fieldGroup(384, func() {
			components.CheckboxWithLabel(terms, "قبول الشروط والأحكام",
				components.CheckboxProps{Title: "قبول الشروط"})
			components.CheckboxWith(terms2, components.CheckboxLabelProps{
				Label:       "قبول الشروط والأحكام",
				Description: "بالنقر على هذا المربع، فإنك توافق على الشروط.",
			}, components.CheckboxProps{Title: "قبول الشروط مع الوصف"})
			components.CheckboxWithLabel(notify, "تفعيل الإشعارات",
				components.CheckboxProps{Title: "تفعيل الإشعارات", Disabled: true})
			components.CheckboxWith(card, components.CheckboxLabelProps{
				Label:       "تفعيل الإشعارات",
				Description: "يمكنك تفعيل أو إلغاء تفعيل الإشعارات في أي وقت.",
				Card:        true,
			}, components.CheckboxProps{Title: "بطاقة الإشعارات"})
		})
	})
}
