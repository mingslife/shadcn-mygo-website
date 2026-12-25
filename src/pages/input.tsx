import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/input/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["basic", "Basic"],
  ["field", "Field"],
  ["field-group", "Field Group"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["file", "File"],
  ["inline", "Inline"],
  ["grid", "Grid"],
  ["required", "Required"],
  ["badge", "Badge"],
  ["input-group", "Input Group"],
  ["button-group", "Button Group"],
  ["form", "Form"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function InputPage() {
  return (
    <DocsPage
      title="Input"
      description="A text input component for forms and user data entry with built-in styling and accessibility features."
      toc={toc}
      prev={{ title: "Hover Card", to: "/docs/components/hover-card" }}
      next={{ title: "Input Group", to: "/docs/components/input-group" }}
    >
      <Example
        id="demo"
        demo="input/demo"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components/input"
)`} />
      <CodeBlock
        lang="go"
        code={`value := ui.NewSignal("")
input.Input(value, input.Props{})`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <Example
        id="basic-example"
        demo="input/basic"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="field">Field</DocHeading>
      <p>
        Use <code>Field</code> with <code>Label</code> and <code>Description</code> to create an input with a label and
        description.
      </p>
      <Example
        id="field-example"
        demo="input/field"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="field-group">Field Group</DocHeading>
      <p>
        Use <code>FieldGroup</code> to show multiple <code>Field</code> blocks and to build forms.
      </p>
      <Example
        id="fieldgroup-example"
        demo="input/fieldgroup"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to disable the input, and on the <code>Field</code> to fade its label and description.
      </p>
      <Example
        id="disabled-example"
        demo="input/disabled"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> to mark the input as invalid. Use a destructive-colored label and a description
        to match the invalid field example.
      </p>
      <Example
        id="invalid-example"
        demo="input/invalid"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="file">File</DocHeading>
      <p>
        Set <code>File</code> to draw a file chooser. Attach <code>OnClick</code> to the returned element
        and update the signal after selection; native apps can use <code>mygo.Dialog.Open</code>.
        The web preview does not open a file dialog.
      </p>
      <Example
        id="file-example"
        demo="input/file"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="inline">Inline</DocHeading>
      <p>
        Use a horizontal row to create an inline input. Pair with <code>Button</code> to create a search input with a
        button.
      </p>
      <Example
        id="inline-example"
        demo="input/inline"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="grid">Grid</DocHeading>
      <p>Use a grid layout to place multiple inputs side by side.</p>
      <Example
        id="grid-example"
        demo="input/grid"
        source={demoSrc}
        height={180}
      />

      <DocHeading id="required">Required</DocHeading>
      <p>
        Set <code>Required</code> on the <code>Field</code> to mark the label. This is visual only; validate the value
        yourself.
      </p>
      <Example
        id="required-example"
        demo="input/required"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="badge">Badge</DocHeading>
      <p>
        Use <code>Badge</code> in the label to highlight a recommended field.
      </p>
      <Example
        id="badge-example"
        demo="input/badge"
        source={demoSrc}
        height={170}
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        To add icons, text, or buttons inside an input, use <code>InputGroup</code>. See the{" "}
        <a href="/docs/components/input-group">Input Group</a> component for more examples.
      </p>
      <Example
        id="input-group-example"
        demo="input/input-group"
        source={demoSrc}
        height={180}
      />

      <DocHeading id="button-group">Button Group</DocHeading>
      <p>
        To add buttons to an input, use <code>ButtonGroup</code>. See the{" "}
        <a href="/docs/components/button-group">Button Group</a> component for more examples.
      </p>
      <Example
        id="button-group-example"
        demo="input/button-group"
        source={demoSrc}
        height={180}
      />

      <DocHeading id="form">Form</DocHeading>
      <p>A full form example with multiple inputs, a select, and buttons. Submit checks that Name is present; Cancel resets the values.</p>
      <Example
        id="form-example"
        demo="input/form"
        source={demoSrc}
        height={560}
        scroll
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the field in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL layout.
        The live example also switches between Arabic, English, and Hebrew.
      </p>
      <Example
        id="rtl-example"
        demo="input/rtl"
        source={demoSrc}
        height={260}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Input</h3>
      <p>
        <code>input.Input(value, p) ui.Element</code> edits the caller-owned string. Use the returned element
        to inspect focus, changes, or file-button clicks. <code>Invalid</code> exposes invalid state as well as styling;
        input types such as email, URL, and search are plain text and require application validation.
      </p>
      <ApiTable
        rows={[
          ["value", "*ui.Signal[string]", "—"],
          ["Placeholder", "string", `""`],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Password", "bool", "false"],
          ["File", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}