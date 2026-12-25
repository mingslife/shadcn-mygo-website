package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var rtlFirst = ui.NewSignal(true)
var rtlSecond = ui.NewSignal(false)
var rtlThird = ui.NewSignal(false)

func RTL() {
	items := []struct {
		title   string
		open    *ui.Signal[bool]
		content string
	}{
		{
			title:   "كيف يمكنني إعادة تعيين كلمة المرور؟",
			open:    rtlFirst,
			content: "انقر على 'نسيت كلمة المرور' في صفحة تسجيل الدخول، أدخل عنوان بريدك الإلكتروني، وسنرسل لك رابطًا لإعادة تعيين كلمة المرور. سينتهي صلاحية الرابط خلال 24 ساعة.",
		},
		{
			title:   "هل يمكنني تغيير خطة الاشتراك الخاصة بي؟",
			open:    rtlSecond,
			content: "نعم، يمكنك ترقية أو تخفيض خطتك في أي وقت من إعدادات حسابك. ستظهر التغييرات في دورة الفوترة التالية.",
		},
		{
			title:   "ما هي طرق الدفع التي تقبلونها؟",
			open:    rtlThird,
			content: "نقبل جميع بطاقات الائتمان الرئيسية و PayPal والتحويلات المصرفية. تتم معالجة جميع المدفوعات بأمان من خلال شركاء الدفع لدينا.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		components.DirectionProvider(components.DirectionRightToLeft, func() {
			components.AccordionSingle(specs, func(i int) {
				body(items[i].content)
			}).Style(s.Width(448))
		})
	})
}
