import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/radiogroup/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["description", "Description"],
  ["choice-card", "Choice Card"],
  ["fieldset", "Fieldset"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function RadioGroupPage() {
  return (
    <DocsPage
      title="Radio Group"
      description="A set of checkable buttons—known as radio buttons—where no more than one of the buttons can be checked at a time."
      toc={toc}
      prev={{ title: "Questionnaire", to: "/docs/components/questionnaire" }}
      next={{ title: "Resizable", to: "/docs/components/resizable" }}
    >
      <Example
        id="demo"
        demo="radio-group/demo"
        source={demoSrc}
        height={200}

      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`density := ui.NewSignal("comfortable")
components.RadioGroup(func() {
    components.RadioGroupItem(density, "default", "Default", components.RadioGroupProps{})
    components.RadioGroupItem(density, "comfortable", "Comfortable", components.RadioGroupProps{})
    components.RadioGroupItem(density, "compact", "Compact", components.RadioGroupProps{})
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>RadioGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.RadioGroup
├── components.RadioGroupItem
└── components.RadioGroupItem`}
      />

      <DocHeading id="description">Description</DocHeading>
      <p>
        Radio group items with a description, as the docs' horizontal <a href="/docs/components/field">Field</a>:{" "}
        <code>RadioGroupItemWith</code> takes a <code>Description</code> and top aligns the circle with the label.
      </p>
      <Example
        id="description-example"
        demo="radio-group/description"
        source={demoSrc}
        height={260}

      />

      <DocHeading id="choice-card">Choice Card</DocHeading>
      <p>
        Set <code>Card</code> to wrap the whole field in a clickable card, as <code>FieldLabel</code> wrapping a{" "}
        <code>Field</code>: the text takes the leading edge and the circle the trailing one.
      </p>
      <Example
        id="choice-card-example"
        demo="radio-group/choice-card"
        source={demoSrc}
        height={320}

      />

      <DocHeading id="fieldset">Fieldset</DocHeading>
      <p>
        Use <a href="/docs/components/field">FieldSet</a> and a label-sized legend to group radio items with a label and
        description. <code>Normal</code> weights the labels 400.
      </p>
      <Example
        id="fieldset-example"
        demo="radio-group/fieldset"
        source={demoSrc}
        height={240}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> on an item to fade it and stop it responding. This example disables only the first item.
      </p>
      <Example
        id="disabled-example"
        demo="radio-group/disabled"
        source={demoSrc}
        height={200}

      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> to ring the circles with the destructive color and color their labels, as{" "}
        <code>aria-invalid</code> on <code>RadioGroupItem</code> with <code>data-invalid</code> on the field. A checked
        circle keeps its primary border.
      </p>
      <Example
        id="invalid-example"
        demo="radio-group/invalid"
        source={demoSrc}
        height={240}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the group in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support: the
        circles move to the reading start and the text aligns to the right.
      </p>
      <Example
        id="rtl-example"
        demo="radio-group/rtl"
        source={demoSrc}
        height={260}

      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>RadioGroup</h3>
      <p>
        <code>RadioGroup(content func()) ui.Element</code> stacks the items with gap 8 and reports the group to
        assistive technology.
      </p>
      <h3>RadioGroupItem / RadioGroupItemWith</h3>
      <p>
        <code>RadioGroupItem(selected *ui.Signal[string], value, label string, RadioGroupProps)</code> draws a circle with a
        clickable medium-weight label beside it. <code>RadioGroupItemWith(selected, value, RadioGroupLabelProps,
        RadioGroupProps)</code> lays the text as a field: an optional description, a normal-weight label, or a clickable
        card.
      </p>
      <ApiTable
        rows={[
          ["selected", "*ui.Signal[string]", "—"],
          ["value", "string", "—"],
          ["Label", "string", "—"],
          ["Description", "string", `""`],
          ["Normal", "bool", "false"],
          ["Card", "bool", "false"],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
        ]}
      />
      <h3>RadioGroupControl</h3>
      <p>
        <code>RadioGroupControl(selected, value, RadioGroupProps)</code> draws the circle alone, for custom layouts.
        Associate a visible caption with <code>LabelledBy</code>.
      </p>
    </DocsPage>
  )
}