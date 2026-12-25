package field

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type paymentState struct {
	name, number, month, year, cvv, comments, result *ui.Signal[string]
	sameAddress                                      *ui.Signal[bool]
}

func newPaymentState() *paymentState {
	return &paymentState{
		name:        ui.NewSignal(""),
		number:      ui.NewSignal(""),
		month:       ui.NewSignal(""),
		year:        ui.NewSignal(""),
		cvv:         ui.NewSignal(""),
		comments:    ui.NewSignal(""),
		result:      ui.NewSignal(""),
		sameAddress: ui.NewSignal(true),
	}
}

var paymentDemo = newPaymentState()
var paymentRTL = newPaymentState()

type paymentCopy struct {
	payment, secure, name, number, numberHelp, month, year, cvv                                  string
	billing, billingHelp, same, comments, commentsPlaceholder, submit, cancel, required, success string
}

var english = paymentCopy{
	"Payment Method", "All transactions are secure and encrypted", "Name on Card", "Card Number",
	"Enter your 16-digit card number", "Month", "Year", "CVV", "Billing Address",
	"The billing address associated with your payment method", "Same as shipping address", "Comments",
	"Add any additional comments", "Submit", "Cancel", "Please complete the required fields.", "Form submitted.",
}

var arabic = paymentCopy{
	"طريقة الدفع", "جميع المعاملات آمنة ومشفرة", "الاسم على البطاقة", "رقم البطاقة",
	"أدخل رقم البطاقة المكون من 16 رقمًا", "الشهر", "السنة", "CVV", "عنوان الفوترة",
	"عنوان الفوترة المرتبط بطريقة الدفع الخاصة بك", "نفس عنوان الشحن", "تعليقات",
	"أضف أي تعليقات إضافية", "إرسال", "إلغاء", "يرجى إكمال الحقول المطلوبة.", "تم إرسال النموذج.",
}

var hebrew = paymentCopy{
	"אמצעי תשלום", "כל העסקאות מאובטחות ומוצפנות", "שם על הכרטיס", "מספר כרטיס",
	"הזן את מספר הכרטיס בן 16 הספרות שלך", "חודש", "שנה", "CVV", "כתובת חיוב",
	"כתובת החיוב המשויכת לאמצעי התשלום שלך", "זהה לכתובת המשלוח", "הערות",
	"הוסף הערות נוספות", "שלח", "בטל", "יש למלא את שדות החובה.", "הטופס נשלח.",
}
var rtlLanguage = ui.NewSignal("Arabic (العربية)")

var months = []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
var years = []string{"2024", "2025", "2026", "2027", "2028", "2029"}

func previewWidth(maxWidth float32) float32 {
	w := ui.Current().Size().Get().Width
	return min(maxWidth, max(1, w-56))
}

func helper(text string) {
	ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(theme.TokensOf().MutedForeground))
}

func fieldSet(title, description string, label bool, content func()) ui.Element {
	return components.FieldSetWith(components.FieldSetProps{
		Legend: title, Description: description, Label: label,
	}, content)
}

func textField(label, description, placeholder string, value *ui.Signal[string], required bool) {
	components.Field(components.FieldProps{Label: label, Description: description, Required: required}, func() ui.Element {
		return components.Input(value, components.InputProps{Placeholder: placeholder})
	})
}

func selectField(label, placeholder string, value *ui.Signal[string], options []string) {
	components.Field(components.FieldProps{Label: label}, func() ui.Element {
		return components.Select(value, components.SelectProps{Options: options, Placeholder: placeholder, Title: label}).Style(s.Width(s.Fill)).Style(s.MinWidth(0))
	})
}

func rtlMonthField(t paymentCopy, value *ui.Signal[string]) {
	if t != arabic {
		selectField(t.month, "MM", value, months)
		return
	}
	labels := []string{"٠١", "٠٢", "٠٣", "٠٤", "٠٥", "٠٦", "٠٧", "٠٨", "٠٩", "١٠", "١١", "١٢"}
	items := make([]components.SelectItem, len(months))
	for i, month := range months {
		items[i] = components.SelectItem{Value: month, Label: labels[i]}
	}
	components.Field(components.FieldProps{Label: t.month}, func() ui.Element {
		return components.Select(value, components.SelectProps{
			Groups: []components.SelectGroup{{Items: items}}, Placeholder: "MM", Title: t.month,
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})
}

func Demo() {
	payment(paymentDemo, english, func(t paymentCopy, value *ui.Signal[string]) {
		selectField(t.month, "MM", value, months)
	})
}

func RTL() {
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(16)).Children(func() {
		components.Select(rtlLanguage, components.SelectProps{
			Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
			Width:   180, Title: "Language",
		})
		ui.Dynamic(func() {
			copy, dir := arabic, components.DirectionRightToLeft
			switch rtlLanguage.Get() {
			case "English":
				copy, dir = english, components.DirectionLeftToRight
			case "Hebrew (עברית)":
				copy = hebrew
			}
			components.DirectionProvider(dir, func() {
				payment(paymentRTL, copy, rtlMonthField)
			})
		})
	})
}

func payment(state *paymentState, t paymentCopy, monthField func(paymentCopy, *ui.Signal[string])) {
	width := previewWidth(448)
	ui.Column().Style(s.Width(width), s.Gap(20)).Children(func() {
		fieldSet(t.payment, t.secure, false, func() {
			textField(t.name, "", "Evil Rabbit", state.name, false)
			textField(t.number, t.numberHelp, "1234 5678 9012 3456", state.number, false)
			if width < 300 {
				ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
					monthField(t, state.month)
					selectField(t.year, "YYYY", state.year, years)
					textField(t.cvv, "", "123", state.cvv, false)
				})
			} else {
				ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
					for _, build := range []func(){
						func() { monthField(t, state.month) },
						func() { selectField(t.year, "YYYY", state.year, years) },
						func() { textField(t.cvv, "", "123", state.cvv, false) },
					} {
						ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(build)
					}
				})
			}
		})
		components.Separator(components.SeparatorHorizontal)
		fieldSet(t.billing, t.billingHelp, false, func() {
			components.CheckboxWith(state.sameAddress, components.CheckboxLabelProps{Label: t.same, Normal: true}, components.CheckboxProps{Title: t.same})
		})
		components.Field(components.FieldProps{Label: t.comments}, func() ui.Element {
			return components.Textarea(state.comments, components.TextareaProps{Placeholder: t.commentsPlaceholder})
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			components.Button(t.submit, components.ButtonProps{}).OnClick(func() {
				if state.name.Peek() == "" || state.number.Peek() == "" || state.cvv.Peek() == "" {
					state.result.Set(t.required)
				} else {
					state.result.Set(t.success)
				}
			})
			components.Button(t.cancel, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				state.name.Set("")
				state.number.Set("")
				state.month.Set("")
				state.year.Set("")
				state.cvv.Set("")
				state.comments.Set("")
				state.result.Set("")
				state.sameAddress.Set(true)
			})
		})
		ui.Dynamic(func() {
			if msg := state.result.Get(); msg != "" {
				helper(msg)
			}
		})
	})
}
