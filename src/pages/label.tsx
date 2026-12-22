import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Callout } from "@/components/ui/callout"
import { PaymentPreview } from "@/pages/field"
import demoSrc from "@catalog/label/demos.go?raw"
import paymentSrc from "@catalog/field/payment.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["label-in-field", "Label in Field"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function LabelPage() {
  return (
    <DocsPage
      title="Label"
      description="Renders an accessible label associated with controls."
      toc={toc}
      prev={{ title: "Kbd", to: "/docs/components/kbd" }}
      next={{ title: "Marker", to: "/docs/components/marker" }}
    >
      <Example
        id="demo"
        demo="label/demo"
        source={demoSrc}
        height={140}
        preview={
          <label className="flex items-center gap-2 text-sm font-medium">
            <input type="checkbox" className="size-4" /> Accept terms and conditions
          </label>
        }
      />

      <Callout>
        For form fields, use the <a href="/docs/components/field">Field</a> component which includes built-in label,
        description, and error handling.
      </Callout>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`email := ui.NewSignal("")
label := components.Label("Your email address", components.LabelProps{})
field := components.Input(email, components.InputProps{})
components.LabelFor(label, field)`}
      />

      <DocHeading id="label-in-field">Label in Field</DocHeading>
      <p>
        For form fields, use the <a href="/docs/components/field">Field</a> component which includes built-in{" "}
        <code>FieldLabel</code>, <code>FieldDescription</code>, and <code>FieldError</code> parts.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Field(components.FieldProps{Label: "Your email address"}, func() ui.Element {
    return components.Input(email, components.InputProps{})
})`}
      />
      <Example id="field-example" demo="field/demo" source={paymentSrc} height={850} scroll preview={<PaymentPreview />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the label and its control in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL
        support.
      </p>
      <Example
        id="rtl-example"
        demo="label/rtl"
        source={demoSrc}
        height={140}
        preview={
          <label dir="rtl" className="flex items-center gap-2 text-sm font-medium">
            <input type="checkbox" className="size-4" /> قبول الشروط والأحكام
          </label>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Label</h3>
      <p>
        <code>Label(text string, p LabelProps) ui.Element</code> draws a text-sm font-medium caption for a control.
      </p>
      <ApiTable
        rows={[
          ["text", "string", "—"],
          ["Disabled", "bool", "false"],
        ]}
      />
      <h3>LabelFor</h3>
      <p>
        <code>LabelFor(label, target ui.Element)</code> binds a built label to its control, as HTML's{" "}
        <code>label[for]</code>: clicking the label focuses the control (or toggles a checkbox or switch), and assistive
        technology reads the label as the control's name. Call it once both are built, in either order.
      </p>
      <ApiTable
        rows={[
          ["label", "ui.Element", "—"],
          ["target", "ui.Element", "—"],
        ]}
      />
    </DocsPage>
  )
}