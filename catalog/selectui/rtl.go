package selectui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type rtlTranslation struct {
	placeholder, fruits, vegetables string
	items                           [8]string
}

var rtlLanguages = []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
var rtlTranslations = []rtlTranslation{
	{"Select a fruit", "Fruits", "Vegetables", [8]string{"Apple", "Banana", "Blueberry", "Grapes", "Pineapple", "Carrot", "Broccoli", "Spinach"}},
	{"اختر فاكهة", "الفواكه", "الخضروات", [8]string{"تفاح", "موز", "توت أزرق", "عنب", "أناناس", "جزر", "بروكلي", "سبانخ"}},
	{"בחר פרי", "פירות", "ירקות", [8]string{"תפוח", "בננה", "אוכמניה", "ענבים", "אננס", "גזר", "ברוקולי", "תרד"}},
}
var rtlValues = [8]string{"apple", "banana", "blueberry", "grapes", "pineapple", "carrot", "broccoli", "spinach"}
var rtlLanguage = ui.NewSignal("Arabic (العربية)")
var rtlFruit = ui.NewSignal("")
var rtlInfoOpen = ui.NewSignal(false)
var rtlInfoIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

func RTL() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Padding(0, 16), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border)).Children(func() {
			components.Select(rtlLanguage, components.SelectProps{Options: rtlLanguages, Width: 144, Title: "Language"}).Style(s.Height(28), s.Radius(tk.Radius-2))
			toggle := components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: rtlInfoIcon, Title: "Translation notice"})
			components.Popover(toggle, rtlInfoOpen, components.PopoverProps{Align: s.End, Width: 224, Padding: 10}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.FontSize(12)).Children(func() {
					for i, note := range []string{
						"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
						"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
						"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
					} {
						if i > 0 {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tk.Border))
						}
						ui.Text(note).Style(s.FixedLineHeight(16))
					}
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Padding(12, 0, 0, 0)).Children(func() {
			ui.Dynamic(func() {
				index := 1
				for i, language := range rtlLanguages {
					if language == rtlLanguage.Get() {
						index = i
						break
					}
				}
				t := rtlTranslations[index]
				dir := components.DirectionRightToLeft
				if index == 0 {
					dir = components.DirectionLeftToRight
				}
				items := make([]components.SelectItem, len(rtlValues))
				for i, value := range rtlValues {
					items[i] = components.SelectItem{Label: t.items[i], Value: value}
				}
				components.DirectionProvider(dir, func() {
					components.Select(rtlFruit, components.SelectProps{
						Placeholder: t.placeholder, Width: 128, Title: "Fruit",
						Groups: []components.SelectGroup{
							{Label: t.fruits, Items: items[:5]},
							{Label: t.vegetables, SeparatorBefore: true, Items: items[5:]},
						},
					})
				})
			})
		})
	})
}
