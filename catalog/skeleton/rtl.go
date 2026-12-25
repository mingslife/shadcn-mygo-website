package skeleton

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var rtlLanguages = []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
var rtlLanguage = ui.NewSignal(rtlLanguages[1])

// RTL shows the hero in the direction of the selected language.
func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(
			s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderColor(func() s.Color { return theme.TokensOf().Border }), s.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			components.Select(rtlLanguage, components.SelectProps{Options: rtlLanguages, Width: 144, Title: "Language"}).
				Style(s.Height(28), s.Radius(theme.TokensOf().Radius-2))
			info := ui.NewSignal(false)
			icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))
			trigger := components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: icon, Title: "Toggle"})
			components.Popover(trigger, info, components.PopoverProps{Align: s.End, Width: 224, Padding: 10}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.FontSize(12)).Children(func() {
					for i, note := range []string{
						"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
						"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
						"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
					} {
						if i > 0 {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(0, -10, 0, -10), s.Background(theme.TokensOf().Border))
						}
						ui.Text(note).Style(s.FixedLineHeight(16))
					}
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				dir := components.DirectionRightToLeft
				if rtlLanguage.Get() == rtlLanguages[0] {
					dir = components.DirectionLeftToRight
				}
				components.DirectionProvider(dir, hero)
			})
		})
	})
}
