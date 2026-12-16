package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var rtlFirst, rtlSecond, rtlThird = true, false, false

func RTL(c *ui.Context) {
	items := []struct {
		title   string
		open    *bool
		content string
	}{
		{
			title:   "كيف يمكنني إعادة تعيين كلمة المرور؟",
			open:    &rtlFirst,
			content: "انقر على 'نسيت كلمة المرور' في صفحة تسجيل الدخول، أدخل عنوان بريدك الإلكتروني، وسنرسل لك رابطًا لإعادة تعيين كلمة المرور. سينتهي صلاحية الرابط خلال 24 ساعة.",
		},
		{
			title:   "هل يمكنني تغيير خطة الاشتراك الخاصة بي؟",
			open:    &rtlSecond,
			content: "نعم، يمكنك ترقية أو تخفيض خطتك في أي وقت من إعدادات حسابك. ستظهر التغييرات في دورة الفوترة التالية.",
		},
		{
			title:   "ما هي طرق الدفع التي تقبلونها؟",
			open:    &rtlThird,
			content: "نقبل جميع بطاقات الائتمان الرئيسية و PayPal والتحويلات المصرفية. تتم معالجة جميع المدفوعات بأمان من خلال شركاء الدفع لدينا.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row(c).Padding(4).Children(func() {
		components.DirectionProvider(c, components.DirectionRightToLeft, func() {
			components.AccordionSingle(c, specs, func(i int) {
				body(c, items[i].content)
			}).Width(448)
		})
	})
}
