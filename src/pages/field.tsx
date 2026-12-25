import { Link } from "react-router-dom"
import { ApiTable } from "@/components/component-page"
import { CodeBlock } from "@/components/code-block"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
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
      <Example id="demo" demo="field/demo" source={paymentSrc} height={850} />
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
          <Example id={`example-${id}`} demo={`field/${id}`} source={id === "rtl" ? paymentSrc : examplesSrc} height={height} />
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
