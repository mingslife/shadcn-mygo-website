import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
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

const densities = [
  ["Default", "Standard spacing for most use cases."],
  ["Comfortable", "More space between elements."],
  ["Compact", "Minimal spacing for dense layouts."],
] as const

function Radio({ checked = false, disabled = false, invalid = false }: { checked?: boolean; disabled?: boolean; invalid?: boolean }) {
  return (
    <span
      className={cn(
        "flex size-4 shrink-0 items-center justify-center rounded-full border",
        checked ? "border-primary bg-primary" : invalid ? "border-destructive" : "border-input",
        invalid && "ring-[3px] ring-destructive/20",
        disabled && "opacity-50"
      )}
    >
      {checked && <span className="size-2 rounded-full bg-primary-foreground" />}
    </span>
  )
}

function Row({
  label,
  description,
  checked,
  disabled,
  invalid,
  normal,
}: {
  label: string
  description?: string
  checked?: boolean
  disabled?: boolean
  invalid?: boolean
  normal?: boolean
}) {
  return (
    <div className={cn("flex gap-2", description ? "items-start" : "items-center")}>
      <span className={description ? "mt-px" : undefined}>
        <Radio checked={checked} disabled={disabled} invalid={invalid} />
      </span>
      <span className={cn("flex flex-col gap-0.5", disabled && "opacity-50")}>
        <span
          className={cn(
            "text-sm leading-snug",
            normal ? "font-normal" : "font-medium",
            invalid ? "text-destructive" : "text-foreground"
          )}
        >
          {label}
        </span>
        {description && <span className="text-sm text-muted-foreground">{description}</span>}
      </span>
    </div>
  )
}

function FieldSetPreview({
  legend,
  description,
  items,
  checked,
  invalid,
}: {
  legend: string
  description: string
  items: string[]
  checked: number
  invalid?: boolean
}) {
  return (
    <div className="flex w-full max-w-xs flex-col gap-3">
      <div className="flex flex-col gap-0.5">
        <span className="text-sm font-medium leading-5">{legend}</span>
        <span className="text-sm text-muted-foreground">{description}</span>
      </div>
      <div className="grid gap-2">
        {items.map((label, i) => (
          <Row key={label} label={label} checked={i === checked} invalid={invalid} normal />
        ))}
      </div>
    </div>
  )
}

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
        preview={
          <div className="grid w-fit gap-2">
            {densities.map(([label], i) => (
              <div key={label} className="flex items-center gap-3">
                <Radio checked={i === 1} />
                <span className="text-sm font-medium">{label}</span>
              </div>
            ))}
          </div>
        }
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
        preview={
          <div className="grid w-fit gap-2">
            {densities.map(([label, description], i) => (
              <Row key={label} label={label} description={description} checked={i === 1} />
            ))}
          </div>
        }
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
        preview={
          <div className="grid w-full max-w-sm gap-2">
            {[
              ["Plus", "For individuals and small teams."],
              ["Pro", "For growing businesses."],
              ["Enterprise", "For large teams and enterprises."],
            ].map(([title, description], i) => (
              <div
                key={title}
                className={cn(
                  "flex items-start gap-2 rounded-lg border p-2.5",
                  i === 0 ? "border-primary/30 bg-primary/5" : "border-border"
                )}
              >
                <span className="flex grow flex-col gap-0.5">
                  <span className="text-sm font-medium leading-snug">{title}</span>
                  <span className="text-sm text-muted-foreground">{description}</span>
                </span>
                <span className="mt-px">
                  <Radio checked={i === 0} />
                </span>
              </div>
            ))}
          </div>
        }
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
        preview={
          <FieldSetPreview
            legend="Subscription Plan"
            description="Yearly and lifetime plans offer significant savings."
            items={["Monthly ($9.99/month)", "Yearly ($99.99/year)", "Lifetime ($299.99)"]}
            checked={0}
          />
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> on an item to fade it and stop it responding.
      </p>
      <Example
        id="disabled-example"
        demo="radio-group/disabled"
        source={demoSrc}
        height={200}
        preview={
          <div className="grid w-fit gap-2">
            <Row label="Disabled" disabled normal />
            <Row label="Option 2" checked normal />
            <Row label="Option 3" normal />
          </div>
        }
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
        preview={
          <FieldSetPreview
            legend="Notification Preferences"
            description="Choose how you want to receive notifications."
            items={["Email only", "SMS only", "Both Email & SMS"]}
            checked={0}
            invalid
          />
        }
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
        preview={
          <div dir="rtl" className="grid w-fit gap-2">
            {[
              ["افتراضي", "تباعد قياسي لمعظم حالات الاستخدام."],
              ["مريح", "مساحة أكبر بين العناصر."],
              ["مضغوط", "تباعد أدنى للتخطيطات الكثيفة."],
            ].map(([label, description], i) => (
              <Row key={label} label={label} description={description} checked={i === 1} />
            ))}
          </div>
        }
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