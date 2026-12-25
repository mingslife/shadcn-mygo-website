package direction

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/card"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var languages = []card.LoginLocale{card.Locale("en"), card.Locale("ar"), card.Locale("he")}

var alertCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

// The AI translation notice the docs' RTL preview puts behind its Toggle
// button, one paragraph per language as the preview chrome shows them.
var translationNote = []string{
	"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
	"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
	"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
}

// Demo starts in Arabic and switches the card's copy and layout together, as
// the docs' Direction preview: a 64-high bar with the sm language select and
// the translation notice behind an info button, then the centered login card.
func Demo() {
	card.ResetLocalizedLogin()
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.Background))
	selected := ui.NewSignal(languages[1].Label)
	root.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(64), s.NoShrink(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, 16, 0, 16), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				// The docs' LanguageSelector uses SelectTrigger size="sm": h-7 (28)
				// and the smaller radius.
				components.Select(selected, components.SelectProps{
					Options: []string{languages[0].Label, languages[1].Label, languages[2].Label},
					Width:   144,
					Title:   "Language",
				}).Style(s.Height(28), s.Radius(tk.Radius-2))
				info := ui.NewSignal(false)
				toggle := components.Button("", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM,
					Icon: alertCircle, Title: "Toggle",
				})
				components.Popover(toggle, info, components.PopoverProps{Align: s.End, Width: 224, Padding: 10}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))).Children(func() {
						rule := func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(0, -10, 0, -10), s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
						}
						for i, note := range translationNote {
							if i > 0 {
								rule()
							}
							ui.Text(note).Style(s.FixedLineHeight(16))
						}
					})
				})
			})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				for _, t := range languages {
					if t.Label == selected.Get() {
						card.LocalizedLogin(t)
						break
					}
				}
			})
		})
	})
}
