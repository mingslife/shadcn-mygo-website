package checkbox

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	terms, terms2 bool = false, true
	notify, card  bool
	invalidOn     bool
	basicOn       bool
	descOn        = true
	disabledOn    bool
	group         = [4]bool{true, true, false, false}
)

// fieldGroup stacks fields with gap 20, as the docs' FieldGroup.
func fieldGroup(c *ui.Context, w float32, content func()) {
	ui.Column(c).Width(w).Gap(20).Children(content)
}

// Demo is the docs' hero: a plain field, one with a description, a disabled
// field and a clickable FieldLabel card.
func Demo(c *ui.Context) {
	fieldGroup(c, 384, func() {
		components.CheckboxWithLabel(c, &terms, "Accept terms and conditions",
			components.CheckboxProps{Title: "Accept terms"})
		components.CheckboxWith(c, &terms2, components.CheckboxLabelProps{
			Label:       "Accept terms and conditions",
			Description: "By clicking this checkbox, you agree to the terms.",
		}, components.CheckboxProps{Title: "Accept terms with description"})
		components.CheckboxWithLabel(c, &notify, "Enable notifications",
			components.CheckboxProps{Title: "Enable notifications", Disabled: true})
		components.CheckboxWith(c, &card, components.CheckboxLabelProps{
			Label:       "Enable notifications",
			Description: "You can enable or disable notifications at any time.",
			Card:        true,
		}, components.CheckboxProps{Title: "Enable notifications card"})
	})
}

// Invalid rings the box and reds the label, as aria-invalid.
func Invalid(c *ui.Context) {
	fieldGroup(c, 224, func() {
		components.CheckboxWith(c, &invalidOn, components.CheckboxLabelProps{
			Label: "Accept terms and conditions",
		}, components.CheckboxProps{Title: "Accept terms invalid", Invalid: true})
	})
}

// Basic pairs the box with a label.
func Basic(c *ui.Context) {
	fieldGroup(c, 224, func() {
		components.CheckboxWithLabel(c, &basicOn, "Accept terms and conditions",
			components.CheckboxProps{Title: "Accept terms basic"})
	})
}

// Description adds muted helper text under the label.
func Description(c *ui.Context) {
	fieldGroup(c, 288, func() {
		components.CheckboxWith(c, &descOn, components.CheckboxLabelProps{
			Label:       "Accept terms and conditions",
			Description: "By clicking this checkbox, you agree to the terms and conditions.",
		}, components.CheckboxProps{Title: "Accept terms described"})
	})
}

// Disabled fades the field and stops it responding.
func Disabled(c *ui.Context) {
	fieldGroup(c, 224, func() {
		components.CheckboxWithLabel(c, &disabledOn, "Enable notifications",
			components.CheckboxProps{Title: "Enable notifications disabled", Disabled: true})
	})
}

// Group is the docs' desktop-items list: a legend, a description and four
// normal-weight fields.
func Group(c *ui.Context) {
	tk := theme.TokensOf(c)
	items := []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"}
	ui.Column(c).Width(320).Gap(16).Children(func() {
		ui.Text(c, "Show these items on the desktop:").FontSize(14).FontWeight(500).
			TextColor(tk.Foreground)
		ui.Text(c, "Select the items you want to show on the desktop.").FontSize(14).
			TextColor(tk.MutedForeground)
		ui.Column(c).Gap(12).FillWidth().Children(func() {
			for i, item := range items {
				i, item := i, item
				components.CheckboxWith(c, &group[i], components.CheckboxLabelProps{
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

var (
	picked                   = [4]bool{true, false, false, false}
	selectAll, lastSelectAll bool
)

// checkCell holds a box in the table's narrow first column: 8 of padding
// as p-2, and no fixed height — the text cells size the row.
func checkCell(c *ui.Context, checked *bool, title string) {
	ui.Column(c).Width(48).Padding(8).Center().Shrink(0).Children(func() {
		components.Checkbox(c, checked, components.CheckboxProps{Title: title})
	})
}

// Table selects rows: the header box selects all, and a chosen row fills
// with the muted color.
func Table(c *ui.Context) {
	tk := theme.TokensOf(c)
	// A flip of the header box sets every row; then the box follows the rows.
	if selectAll != lastSelectAll {
		for i := range picked {
			picked[i] = selectAll
		}
	}
	selectAll = picked[0] && picked[1] && picked[2] && picked[3]
	lastSelectAll = selectAll

	// Full-bleed with the docs' preview padding (p-4 md:p-8): room around
	// the table, which fills the width left.
	ui.Column(c).Fill().Background(tk.Background).Padding(32).Children(func() {
		table(c, tk)
	})
}

func table(c *ui.Context, tk *theme.Tokens) {
	components.Table(c, components.TableProps{}, func() {
		components.TableHeader(c, func() {
			components.TableRow(c, func() {
				checkCell(c, &selectAll, "Select all")
				components.TableHeaderCell(c, "Name")
				components.TableHeaderCell(c, "Email").Grow(2)
				components.TableHeaderCell(c, "Role")
			})
		})
		components.TableBody(c, func() {
			for i, p := range people {
				i, p := i, p
				components.TableSelectedRow(c, picked[i], func() {
					checkCell(c, &picked[i], "Select "+p[0])
					ui.Column(c).Padding(8).Grow(1).Children(func() {
						ui.Text(c, p[0]).SingleLine().FontSize(14).FontWeight(500).
							FixedLineHeight(20).TextColor(tk.Foreground)
					})
					components.TableCell(c, p[1]).Grow(2)
					components.TableCell(c, p[2])
				})
			}
		})
	})
}

// RTL lays the hero out right to left with Arabic labels.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		fieldGroup(c, 384, func() {
			components.CheckboxWithLabel(c, &terms, "قبول الشروط والأحكام",
				components.CheckboxProps{Title: "قبول الشروط"})
			components.CheckboxWith(c, &terms2, components.CheckboxLabelProps{
				Label:       "قبول الشروط والأحكام",
				Description: "بالنقر على هذا المربع، فإنك توافق على الشروط.",
			}, components.CheckboxProps{Title: "قبول الشروط مع الوصف"})
			components.CheckboxWithLabel(c, &notify, "تفعيل الإشعارات",
				components.CheckboxProps{Title: "تفعيل الإشعارات", Disabled: true})
			components.CheckboxWith(c, &card, components.CheckboxLabelProps{
				Label:       "تفعيل الإشعارات",
				Description: "يمكنك تفعيل أو إلغاء تفعيل الإشعارات في أي وقت.",
				Card:        true,
			}, components.CheckboxProps{Title: "بطاقة الإشعارات"})
		})
	})
}
