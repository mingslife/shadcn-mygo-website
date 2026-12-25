import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/textarea/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["field", "Field"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["button", "Button"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function TextareaPage() {
  return (
    <DocsPage
      title="Textarea"
      description="Displays a form textarea or a component that looks like a textarea."
      toc={toc}
      prev={{ title: "Tabs", to: "/docs/components/tabs" }}
      next={{ title: "Toast", to: "/docs/components/toast" }}
    >
      <Example
        id="demo"
        demo="textarea/demo"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`message := ui.NewSignal("")
components.Textarea(message, components.TextareaProps{Placeholder: "Type your message here."})`} />

      <DocHeading id="field">Field</DocHeading>
      <p>Use <code>FieldLabel</code> and <code>FieldDescription</code> to associate a label and description with the textarea.</p>
      <Example
        id="field-example"
        demo="textarea/field"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled</code> on the textarea to disable it, and on the <code>Field</code> to dim its label.</p>
      <Example
        id="disabled-example"
        demo="textarea/disabled"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>Set <code>Invalid</code> on the textarea and associate a description with the validation message.</p>
      <Example
        id="invalid-example"
        demo="textarea/invalid"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="button">Button</DocHeading>
      <p>Pair with <code>Button</code> to create a textarea with a submit button.</p>
      <Example
        id="button-example"
        demo="textarea/button"
        source={demoSrc}
        height={220}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for right-to-left layouts.</p>
      <Example
        id="rtl-example"
        demo="textarea/rtl"
        source={demoSrc}
        height={240}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Textarea</h3>
      <p>
        <code>components.Textarea(value, props) ui.Element</code> edits the caller-owned string signal and returns the
        control element. It is at least 64 DIPs tall and grows with its content by default.
        Set <code>MaxRows</code> to cap growth and scroll beyond it, or <code>Height</code> to fix the height in DIPs.
      </p>
      <ApiTable rows={[
        ["value", "*ui.Signal[string]", "—"],
        ["Placeholder", "string", '""'],
        ["Disabled", "bool", "false"],
        ["Invalid", "bool", "false"],
        ["MinRows", "int", "3"],
        ["MaxRows", "int", "0 (no cap)"],
        ["Height", "float32", "0 (auto-grow)"],
      ]} />
    </DocsPage>
  )
}