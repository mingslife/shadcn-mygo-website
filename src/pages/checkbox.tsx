import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/checkbox/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["checked-state", "Checked State"],
  ["invalid-state", "Invalid State"],
  ["basic", "Basic"],
  ["description", "Description"],
  ["disabled", "Disabled"],
  ["group", "Group"],
  ["table", "Table"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CheckboxPage() {
  return (
    <DocsPage
      title="Checkbox"
      description="A control that allows the user to toggle between checked and not checked."
      toc={toc}
      prev={{ title: "Chart", to: "/docs/components/chart" }}
      next={{ title: "Code Block", to: "/docs/components/code-block" }}
    >
      <Example
        id="demo"
        demo="checkbox/demo"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`accept := ui.NewSignal(false)
components.Checkbox(accept, components.CheckboxProps{})`}
      />

      <DocHeading id="checked-state">Checked State</DocHeading>
      <p>
        The checkbox binds to your <code>*ui.Signal[bool]</code>: the pointer is the controlled
        checkbox — read the signal to render the state, set it to change it.
      </p>
      <CodeBlock
        lang="go"
        code={`accept := ui.NewSignal(false)
components.Checkbox(accept, components.CheckboxProps{})
// Write to control the state from elsewhere.
accept.Set(true)`}
      />

      <DocHeading id="invalid-state">Invalid State</DocHeading>
      <p>
        Set <code>Invalid</code> to ring the box in the destructive color and red the
        label, as <code>aria-invalid</code> with <code>data-invalid</code> on the field.
      </p>
      <Example
        id="invalid-example"
        demo="checkbox/invalid"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>
        Pair the checkbox with a label using <code>components.CheckboxWithLabel</code>;
        clicking the label toggles the box, as <code>Field</code> and <code>FieldLabel</code>.
      </p>
      <Example
        id="basic-example"
        demo="checkbox/basic"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="description">Description</DocHeading>
      <p>
        Use <code>components.CheckboxWith</code> with a <code>Description</code> for
        helper text under the label.
      </p>
      <Example
        id="description-example"
        demo="checkbox/description"
        source={demoSrc}
        height={190}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the field and prevent interaction.
      </p>
      <Example
        id="disabled-example"
        demo="checkbox/disabled"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="group">Group</DocHeading>
      <p>Use multiple fields to create a checkbox list.</p>
      <Example
        id="group-example"
        demo="checkbox/group"
        source={demoSrc}
        height={280}
      />

      <DocHeading id="table">Table</DocHeading>
      <Example
        id="table-example"
        demo="checkbox/table"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the fields in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the boxes lead from the right.
      </p>
      <Example
        id="rtl-example"
        demo="checkbox/rtl"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Checkbox</h3>
      <p>
        The 16×16 box bound to your <code>*ui.Signal[bool]</code>; a click flips it.
      </p>
      <ApiTable
        rows={[
          ["checked", "*ui.Signal[bool]", "—"],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Title", "string", '""'],
        ]}
      />
      <h3>CheckboxWithLabel / CheckboxWith</h3>
      <p>
        The box beside a clickable label; <code>CheckboxWith</code> adds a description,
        normal-weight labels and the clickable card frame.
      </p>
      <ApiTable
        rows={[
          ["Label", "string", '""'],
          ["Description", "string", '""'],
          ["Normal", "bool", "false"],
          ["Card", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}
