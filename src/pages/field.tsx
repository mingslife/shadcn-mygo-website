import { type ReactNode, useState } from "react"
import { Link } from "react-router-dom"
import { ApiTable } from "@/components/component-page"
import { CodeBlock } from "@/components/code-block"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import paymentSrc from "@catalog/field/payment.go?raw"
import examplesSrc from "@catalog/field/examples.go?raw"

const examples = [
  ["input", "Input", 340],
  ["textarea", "Textarea", 300],
  ["select", "Select", 300],
  ["slider", "Slider", 300],
  ["fieldset", "Fieldset", 360],
  ["checkbox", "Checkbox", 512],
  ["radio", "Radio", 360],
  ["switch", "Switch", 260],
  ["choice-card", "Choice Card", 420],
  ["group", "Field Group", 384],
  ["rtl", "RTL", 900],
  ["responsive", "Responsive Layout", 500],
] as const

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["anatomy", "Anatomy"],
  ["form", "Form"],
  ...examples.map(([id, title]): TocItem => [id, title]),
  ["validation-and-errors", "Validation and Errors"],
  ["accessibility", "Accessibility"],
  ["api-reference", "API Reference"],
]

export function FieldPage() {
  return (
    <DocsPage
      title="Field"
      description="Combine labels, controls, and help text to compose accessible form fields and grouped inputs."
      toc={toc}
      prev={{ title: "Empty", to: "/docs/components/empty" }}
      next={{ title: "Hover Card", to: "/docs/components/hover-card" }}
    >
      <Example id="demo" demo="field/demo" source={paymentSrc} height={850} preview={<PaymentPreview />} />
      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

name := ui.NewSignal("")
components.FieldSetWith(components.FieldSetProps{
    Legend: "Profile",
    Description: "This appears on invoices and emails.",
}, func() {
    components.FieldGroup(func() {
        components.Field(components.FieldProps{
            Label: "Full name",
            Description: "This appears on invoices and emails.",
        }, func() ui.Element {
            return components.Input(name, components.InputProps{Placeholder: "Evil Rabbit"})
        })
    })
})`} />
      <DocHeading id="composition">Composition</DocHeading>
      <p>Compose a field with a control, optional help text and a validation message. Group related fields in a set.</p>
      <CodeBlock lang="text" code={`FieldSet
├── Legend
└── FieldGroup
    ├── Field (label, control, description or error)
    └── Field (label, control)`} />
      <DocHeading id="anatomy">Anatomy</DocHeading>
      <p><code>Field</code> binds a label to the control returned by its callback. Its description or error appears alongside the control. Use <code>FieldGroup</code> and <code>FieldSet</code> to arrange related fields.</p>
      <DocHeading id="form">Form</DocHeading>
      <p>Keep form values in MyGo state and combine fields with your own validation and submission logic.</p>
      {examples.map(([id, title, height]) => (
        <section key={id}>
          <DocHeading id={id}>{title}</DocHeading>
          {id === "choice-card" && <p>Use a selectable card to group a choice with its description.</p>}
          {id === "group" && <p>Stack related fields and separate sections when needed.</p>}
          {id === "rtl" && <p>Use the <Link to="/docs/components/direction">Direction</Link> provider to render fields in right-to-left languages.</p>}
          {id === "responsive" && <p>Adjust field layout to the available width so controls remain usable on narrow screens.</p>}
          <Example id={`example-${id}`} demo={`field/${id}`} source={id === "rtl" ? paymentSrc : examplesSrc} height={height} preview={<FieldPreview kind={id} />} />
        </section>
      ))}
      <DocHeading id="validation-and-errors">Validation and Errors</DocHeading>
      <p>Set <code>Error</code> to display a validation message in the destructive color. Validate the value in your application and update the control’s invalid state as appropriate.</p>
      <CodeBlock lang="go" code={`components.Field(components.FieldProps{
    Label: "Email",
    Error: "Enter a valid email address.",
}, func() ui.Element {
    return components.Input(email, components.InputProps{Invalid: true})
})`} />
      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>Return the control from the field callback so its label is associated with it. Use clear legends, labels, and validation messages for related controls.</p>
      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>FieldProps</h3>
      <p>Options for <code>Field(props, control)</code>.</p>
      <ApiTable rows={[
        ["Label", "string", '""'],
        ["Description", "string", '""'],
        ["Error", "string", '""'],
        ["Required", "bool", "false"],
        ["Horizontal", "bool", "false"],
        ["Disabled", "bool", "false"],
      ]} />
      <p><code>Required</code> adds a visual marker; validate the value separately. <code>Disabled</code> dims the label and description; disable the control itself as well.</p>
      <h3>FieldSet</h3>
      <p><code>FieldSet(legend, content)</code> groups fields with a legend. Use <code>FieldSetWith</code> to associate a description and choose a label-sized legend.</p>
      <ApiTable rows={[["legend", "string", "required"], ["content", "func()", "required"]]} />
      <p><code>FieldSetProps</code> configures <code>FieldSetWith(props, content)</code>:</p>
      <ApiTable rows={[["Legend", "string", '""'], ["Description", "string", '""'], ["Label", "bool", "false"]]} />
      <h3>FieldGroup</h3>
      <p><code>FieldGroup(content)</code> stacks related fields.</p>
      <ApiTable rows={[["content", "func()", "required"]]} />
      <h3>FieldRoot</h3>
      <p>For custom compositions, <code>FieldRoot(orientation, content)</code> creates the wrapper. Use <code>FieldVertical</code> or <code>FieldHorizontal</code>; <code>FieldResponsive(width, breakpoint)</code> selects an orientation for the available width.</p>
      <ApiTable rows={[["orientation", "FieldOrientation", "required"], ["content", "func()", "required"]]} />
      <h3>FieldContent</h3>
      <p><code>FieldContent(content)</code> groups labels and descriptions in a flexible column.</p>
      <ApiTable rows={[["content", "func()", "required"]]} />
      <h3>FieldLabel</h3>
      <p><code>FieldLabel(text, disabled)</code> draws a label. For a custom composition, bind it to a control explicitly; the <code>Field</code> helper does this automatically.</p>
      <ApiTable rows={[["text", "string", "required"], ["disabled", "bool", "required"]]} />
      <h3>FieldTitle</h3>
      <p><code>FieldTitle(text)</code> draws a visual caption.</p>
      <ApiTable rows={[["text", "string", "required"]]} />
      <h3>FieldDescription</h3>
      <p><code>FieldDescription(text, disabled)</code> draws helper text.</p>
      <ApiTable rows={[["text", "string", "required"], ["disabled", "bool", "required"]]} />
      <h3>FieldError</h3>
      <p><code>FieldError(text)</code> draws an alert for a non-empty error message.</p>
      <ApiTable rows={[["text", "string", "required"]]} />
      <h3>FieldLegend</h3>
      <p><code>FieldLegend(text)</code> draws a group heading.</p>
      <ApiTable rows={[["text", "string", "required"]]} />
      <h3>FieldSeparator</h3>
      <p><code>FieldSeparator(text)</code> draws a separator with an optional caption.</p>
      <ApiTable rows={[["text", "string", '"" (no caption)']]} />
    </DocsPage>
  )
}

const inputClass = "h-8 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
const descClass = "text-sm leading-relaxed text-muted-foreground"

function FormField({ label, description, children }: { label: string; description?: string; children: ReactNode }) {
  return <label className="grid gap-2 text-sm"><span className="font-medium">{label}</span>{children}{description && <span className={descClass}>{description}</span>}</label>
}

function Input({ placeholder, type = "text" }: { placeholder: string; type?: string }) {
  return <input className={inputClass} placeholder={placeholder} type={type} />
}

// PaymentPreview is the field/demo React fallback, reused by the Label page's
// "Label in Field" section, which shows the same official demo.
export function PaymentPreview({ rtl = false }: { rtl?: boolean }) {
  const [language, setLanguage] = useState<"en" | "ar" | "he">(rtl ? "ar" : "en")
  const copy = {
    en: ["Payment Method", "All transactions are secure and encrypted", "Name on Card", "Card Number", "Enter your 16-digit card number", "Month", "Year", "Billing Address", "The billing address associated with your payment method", "Same as shipping address", "Comments", "Add any additional comments", "Submit", "Cancel"],
    ar: ["طريقة الدفع", "جميع المعاملات آمنة ومشفرة", "الاسم على البطاقة", "رقم البطاقة", "أدخل رقم البطاقة المكون من 16 رقمًا", "الشهر", "السنة", "عنوان الفوترة", "عنوان الفوترة المرتبط بطريقة الدفع الخاصة بك", "نفس عنوان الشحن", "تعليقات", "أضف أي تعليقات إضافية", "إرسال", "إلغاء"],
    he: ["אמצעי תשלום", "כל העסקאות מאובטחות ומוצפנות", "שם על הכרטיס", "מספר כרטיס", "הזן את מספר הכרטיס בן 16 הספרות שלך", "חודש", "שנה", "כתובת חיוב", "כתובת החיוב המשויכת לאמצעי התשלום שלך", "זהה לכתובת המשלוח", "הערות", "הוסף הערות נוספות", "שלח", "בטל"],
  }[language]
  return (
    <div className="w-full max-w-md text-sm">
      {rtl && <select aria-label="Language" className={`${inputClass} mb-4 w-36`} value={language} onChange={event => setLanguage(event.target.value as "en" | "ar" | "he")}><option value="en">English</option><option value="ar">Arabic (العربية)</option><option value="he">Hebrew (עברית)</option></select>}
      <form className="grid gap-6" dir={language === "en" ? "ltr" : "rtl"} onSubmit={event => event.preventDefault()}>
        <fieldset className="grid gap-4"><legend className="text-base font-medium">{copy[0]}</legend><p className={descClass}>{copy[1]}</p>
          <FormField label={copy[2]}><Input placeholder="Evil Rabbit" /></FormField>
          <FormField label={copy[3]} description={copy[4]}><Input placeholder="1234 5678 9012 3456" /></FormField>
          <div className="grid grid-cols-3 gap-4"><FormField label={copy[5]}><select className={inputClass} defaultValue=""><option value="">MM</option>{Array.from({ length: 12 }, (_, i) => <option key={i} value={String(i + 1).padStart(2, "0")}>{language === "ar" ? String(i + 1).padStart(2, "0").replace(/\d/g, digit => "٠١٢٣٤٥٦٧٨٩"[Number(digit)]) : String(i + 1).padStart(2, "0")}</option>)}</select></FormField><FormField label={copy[6]}><select className={inputClass} defaultValue=""><option value="">YYYY</option>{[2024, 2025, 2026, 2027, 2028, 2029].map(y => <option key={y}>{y}</option>)}</select></FormField><FormField label="CVV"><Input placeholder="123" /></FormField></div>
        </fieldset>
        <hr />
        <fieldset className="grid gap-4"><legend className="text-base font-medium">{copy[7]}</legend><p className={descClass}>{copy[8]}</p><label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{copy[9]}</label></fieldset>
        <FormField label={copy[10]}><textarea className={`${inputClass} h-20 resize-none py-2`} placeholder={copy[11]} /></FormField>
        <div className="flex gap-2"><Button type="submit">{copy[12]}</Button><Button type="button" variant="outline">{copy[13]}</Button></div>
      </form>
    </div>
  )
}

function FieldPreview({ kind }: { kind: typeof examples[number][0] }) {
  if (kind === "rtl") return <PaymentPreview rtl />
  const checkbox = (text: string, checked = false, disabled = false) => <label key={text} className="flex items-center gap-2"><input type="checkbox" defaultChecked={checked} disabled={disabled} />{text}</label>
  let content: ReactNode
  switch (kind) {
    case "input": return <div className="grid w-full max-w-xs gap-5 text-sm"><FormField label="Username" description="Choose a unique username for your account."><Input placeholder="Max Leiter" /></FormField><label className="grid gap-2"><span className="font-medium">Password</span><span className={`-mt-1 ${descClass}`}>Must be at least 8 characters long.</span><Input placeholder="••••••••" type="password" /></label></div>
    case "textarea": content = <FormField label="Feedback" description="Share your thoughts about our service."><textarea className={`${inputClass} h-24 resize-none py-2`} placeholder="Your feedback helps us improve..." /></FormField>; break
    case "select": content = <FormField label="Department" description="Select your department or area of work."><select className={inputClass} defaultValue=""><option value="">Choose department</option>{["Engineering", "Design", "Marketing", "Sales", "Customer Support", "Human Resources", "Finance", "Operations"].map(v => <option key={v}>{v}</option>)}</select></FormField>; break
    case "slider": content = <PriceRangePreview />; break
    case "fieldset": content = <><p className="text-base font-medium">Address Information</p><p className={descClass}>We need your address to deliver your order.</p><FormField label="Street Address"><Input placeholder="123 Main St" /></FormField><div className="grid grid-cols-2 gap-4"><FormField label="City"><Input placeholder="New York" /></FormField><FormField label="Postal Code"><Input placeholder="90502" /></FormField></div></>; break
    case "checkbox": content = <><p className="font-medium">Show these items on the desktop</p><p className={descClass}>Select the items you want to show on the desktop.</p>{["Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"].map(v => checkbox(v))}<hr />{checkbox("Sync Desktop & Documents folders", true)}<p className={descClass}>Your Desktop & Documents folders are being synced with iCloud Drive. You can access them from other devices.</p></>; break
    case "radio": content = <><p className="font-medium">Subscription Plan</p><p className={descClass}>Yearly and lifetime plans offer significant savings.</p><div className="grid gap-2">{["Monthly ($9.99/month)", "Yearly ($99.99/year)", "Lifetime ($299.99)"].map((v, i) => <label key={v} className="flex items-center gap-2"><input type="radio" name="plan" defaultChecked={i === 0} className="relative size-4 shrink-0 appearance-none rounded-full border border-input checked:border-primary checked:bg-primary checked:after:absolute checked:after:inset-1 checked:after:rounded-full checked:after:bg-primary-foreground focus-visible:outline-2 focus-visible:outline-ring" />{v}</label>)}</div></>; break
    case "switch": content = <label className="flex items-center justify-between gap-6 font-medium">Multi-factor authentication<input type="checkbox" role="switch" /></label>; break
    case "choice-card": content = <><p className="font-medium">Compute Environment</p><p className={descClass}>Select the compute environment for your cluster.</p><div className="grid gap-2">{[["Kubernetes", "Run GPU workloads on a K8s cluster."], ["Virtual Machine", "Access a cluster to run GPU workloads."]].map(([title, description], i) => <label key={title} className="flex cursor-pointer items-start gap-2 rounded-lg border p-2.5 hover:bg-muted/50 has-[:checked]:border-primary/30 has-[:checked]:bg-primary/5 dark:has-[:checked]:border-primary/20 dark:has-[:checked]:bg-primary/10"><span className="grid flex-1 gap-0.5"><span className="font-medium leading-snug">{title}</span><span className={descClass}>{description}</span></span><input type="radio" name="environment" defaultChecked={i === 0} className="relative mt-px size-4 shrink-0 appearance-none rounded-full border border-input checked:border-primary checked:bg-primary checked:after:absolute checked:after:inset-1 checked:after:rounded-full checked:after:bg-primary-foreground focus-visible:outline-2 focus-visible:outline-ring" /></label>)}</div></>; break
    case "group": content = <><p className="font-medium">Responses</p><p className={descClass}>Get notified when ChatGPT responds to requests that take time, like research or image generation.</p>{checkbox("Push notifications", true, true)}<hr /><p className="font-medium">Tasks</p><p className={descClass}>Get notified when tasks you&apos;ve created have updates. <a href="#" onClick={e => e.preventDefault()} className="underline">Manage tasks</a></p>{checkbox("Push notifications")}{checkbox("Email notifications")}</>; break
    case "responsive": return <div className="@container w-full max-w-lg text-sm"><div className="grid gap-4"><div><p className="text-base font-medium">Profile</p><p className={`mt-1 ${descClass}`}>Fill in your profile information.</p></div><div className="flex flex-col gap-2 @md:flex-row @md:items-start"><label htmlFor="responsive-name" className="grid flex-1 gap-0.5"><span className="font-medium">Name</span><span className={descClass}>Provide your full name for identification</span></label><input id="responsive-name" className={`${inputClass} @md:w-auto`} placeholder="Evil Rabbit" /></div><div className="flex flex-col gap-2 @md:flex-row"><Button>Submit</Button><Button variant="outline">Cancel</Button></div></div></div>
  }
  return <div className="grid w-full max-w-xs gap-3 text-sm">{content}</div>
}

function PriceRangePreview() {
  const [minimum, setMinimum] = useState(200)
  const [maximum, setMaximum] = useState(800)
  const thumbClass = "pointer-events-none absolute inset-0 m-0 h-5 w-full appearance-none bg-transparent [&::-webkit-slider-thumb]:pointer-events-auto [&::-webkit-slider-thumb]:size-4 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border [&::-webkit-slider-thumb]:border-primary [&::-webkit-slider-thumb]:bg-background [&::-moz-range-thumb]:pointer-events-auto [&::-moz-range-thumb]:size-4 [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border [&::-moz-range-thumb]:border-primary [&::-moz-range-thumb]:bg-background"
  return (
    <>
      <p className="font-medium">Price Range</p>
      <p className={descClass}>Set your budget range (${minimum} - ${maximum}).</p>
      <div className="relative mt-2 h-5 w-full" onPointerDown={event => {
        if (event.target !== event.currentTarget) return
        const bounds = event.currentTarget.getBoundingClientRect()
        const value = Math.max(0, Math.min(1000, Math.round(((event.clientX - bounds.left - 8) / Math.max(1, bounds.width - 16)) * 100) * 10))
        if (Math.abs(value - minimum) <= Math.abs(value - maximum)) setMinimum(Math.min(value, maximum))
        else setMaximum(Math.max(value, minimum))
      }}>
        <div className="pointer-events-none absolute inset-x-0 top-2 h-1 rounded-full bg-muted" />
        <div className="pointer-events-none absolute top-2 h-1 rounded-full bg-primary" style={{ left: `calc(8px + (100% - 16px) * ${minimum / 1000})`, right: `calc(8px + (100% - 16px) * ${1 - maximum / 1000})` }} />
        <input className={thumbClass} aria-label="Minimum price" type="range" min="0" max="1000" step="10" value={minimum} onChange={event => setMinimum(Math.min(+event.target.value, maximum))} />
        <input className={thumbClass} aria-label="Maximum price" type="range" min="0" max="1000" step="10" value={maximum} onChange={event => setMaximum(Math.max(+event.target.value, minimum))} />
      </div>
    </>
  )
}