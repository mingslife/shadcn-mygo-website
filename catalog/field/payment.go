package field

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type paymentState struct {
	name, number, month, year, cvv, comments, result string
	sameAddress                                      bool
}

var paymentDemo = paymentState{sameAddress: true}
var paymentRTL = paymentState{sameAddress: true}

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
var rtlLanguage = "Arabic (العربية)"

var months = []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
var years = []string{"2024", "2025", "2026", "2027", "2028", "2029"}

func previewWidth(c *ui.Context, maxWidth float32) float32 {
	w, _ := c.Size()
	return min(maxWidth, max(1, w-56))
}

func helper(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(14).LineHeight(1.5).TextColor(theme.TokensOf(c).MutedForeground)
}

func fieldSet(c *ui.Context, title, description string, label bool, content func()) ui.Element {
	return components.FieldSetWith(c, components.FieldSetProps{
		Legend: title, Description: description, Label: label,
	}, content)
}

func textField(c *ui.Context, label, description, placeholder string, value *string, required bool) {
	components.Field(c, components.FieldProps{Label: label, Description: description, Required: required}, func() ui.Element {
		return components.Input(c, value, components.InputProps{Placeholder: placeholder})
	})
}

func selectField(c *ui.Context, label, placeholder string, value *string, options []string) {
	components.Field(c, components.FieldProps{Label: label}, func() ui.Element {
		return components.Select(c, value, components.SelectProps{Options: options, Placeholder: placeholder, Title: label}).FillWidth().MinWidth(0)
	})
}

func Demo(c *ui.Context) { payment(c, &paymentDemo, english) }

func RTL(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 448)).Gap(16).Children(func() {
		components.Select(c, &rtlLanguage, components.SelectProps{
			Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
			Width:   180, Title: "Language",
		})
		copy, dir := arabic, components.DirectionRightToLeft
		switch rtlLanguage {
		case "English":
			copy, dir = english, components.DirectionLeftToRight
		case "Hebrew (עברית)":
			copy = hebrew
		}
		components.DirectionProvider(c, dir, func() {
			payment(c, &paymentRTL, copy)
		})
	})
}

func payment(c *ui.Context, state *paymentState, t paymentCopy) {
	width := previewWidth(c, 448)
	ui.Column(c).Width(width).Gap(20).Children(func() {
		fieldSet(c, t.payment, t.secure, false, func() {
			textField(c, t.name, "", "Evil Rabbit", &state.name, true)
			textField(c, t.number, t.numberHelp, "1234 5678 9012 3456", &state.number, true)
			buildExpiration := func() {
				selectField(c, t.month, "MM", &state.month, months)
				selectField(c, t.year, "YYYY", &state.year, years)
				textField(c, t.cvv, "", "123", &state.cvv, true)
			}
			if width < 300 {
				ui.Column(c).Gap(12).FillWidth().Children(buildExpiration)
			} else {
				ui.Row(c).Gap(12).FillWidth().Children(func() {
					for _, build := range []func(){
						func() { selectField(c, t.month, "MM", &state.month, months) },
						func() { selectField(c, t.year, "YYYY", &state.year, years) },
						func() { textField(c, t.cvv, "", "123", &state.cvv, true) },
					} {
						ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(build)
					}
				})
			}
		})
		components.Separator(c, components.SeparatorHorizontal)
		fieldSet(c, t.billing, t.billingHelp, false, func() {
			components.CheckboxWithLabel(c, &state.sameAddress, t.same, components.CheckboxProps{Title: t.same})
		})
		components.Field(c, components.FieldProps{Label: t.comments}, func() ui.Element {
			return components.Textarea(c, &state.comments, components.TextareaProps{Placeholder: t.commentsPlaceholder})
		})
		ui.Row(c).Gap(8).Wrap().Children(func() {
			components.Button(c, t.submit, components.ButtonProps{}).OnClick(func() {
				if state.name == "" || state.number == "" || state.cvv == "" {
					state.result = t.required
				} else {
					state.result = t.success
				}
			})
			components.Button(c, t.cancel, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				*state = paymentState{sameAddress: true}
			})
		})
		if state.result != "" {
			helper(c, state.result)
		}
	})
}
