import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/selectui/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["align-item-with-trigger", "Align Item With Trigger"],
  ["groups", "Groups"],
  ["scrollable", "Scrollable"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function SelectPage() {
  return (
    <DocsPage
      title="Select"
      description="Displays a list of options for the user to pick from—triggered by a button."
      toc={toc}
      prev={{ title: "Scroll Area", to: "/docs/components/scroll-area" }}
      next={{ title: "Separator", to: "/docs/components/separator" }}
    >
      <Example
        id="demo"
        demo="select/demo"
        source={demoSrc}
        height={380}
        scroll

      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`} />
      <CodeBlock
        lang="go"
        code={`fruit := ui.NewSignal("")
components.Select(fruit, components.SelectProps{
    Placeholder: "Select a fruit",
    Width:       192,
    Groups: []components.SelectGroup{
        {Label: "Fruits", Items: []components.SelectItem{
            {Label: "Apple", Value: "apple"},
            {Label: "Banana", Value: "banana"},
            {Label: "Blueberry", Value: "blueberry"},
        }},
    },
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        A <code>Select</code> is a trigger showing the chosen label and a popup of <code>Groups</code>. Each group carries
        a <code>Label</code> and its <code>Items</code>; <code>SeparatorBefore</code> draws a rule above it:
      </p>
      <CodeBlock
        lang="text"
        code={`components.SelectProps
├── Placeholder / Width / Title
└── Groups []SelectGroup
    ├── SelectGroup{Label: "Fruits"}
    │   └── Items []SelectItem{Label, Value}
    ├── SelectSeparator (SeparatorBefore)
    └── SelectGroup{Label: "Vegetables"}
        └── Items []SelectItem{Label, Value}`}
      />

      <DocHeading id="align-item-with-trigger">Align Item With Trigger</DocHeading>
      <p>
        The official example can align the selected item with the trigger. MyGo currently places the popup at the
        trigger edge regardless of <code>AlignItemWithTrigger</code>; the switch is disabled until item alignment is supported.
      </p>
      <Example
        id="align-item-example"
        demo="select/align-item"
        source={demoSrc}
        height={380}
        scroll
      />

      <DocHeading id="groups">Groups</DocHeading>
      <p>
        Use <code>Groups</code> with a <code>Label</code> per run and <code>SeparatorBefore</code> to organize items, as{" "}
        <code>SelectGroup</code>, <code>SelectLabel</code> and <code>SelectSeparator</code>.
      </p>
      <Example
        id="groups-example"
        demo="select/groups"
        source={demoSrc}
        height={380}
        scroll

      />

      <DocHeading id="scrollable">Scrollable</DocHeading>
      <p>A select with many items that scrolls.</p>
      <Example
        id="scrollable-example"
        demo="select/scrollable"
        source={demoSrc}
        height={480}
        scroll

      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the trigger and stop it responding. An <code>Item</code>'s{" "}
        <code>Disabled</code> fades just that choice and leaves it out of the keys' and pointer's way.
      </p>
      <Example
        id="disabled-example"
        demo="select/disabled"
        source={demoSrc}
        height={380}

      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> on the select and wrap it in a <code>Field</code> with an <code>Error</code> to show the
        destructive state, as <code>aria-invalid</code> on <code>SelectTrigger</code> with <code>data-invalid</code> on
        the field.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Field(components.FieldProps{
    Label: "Fruit", Error: "Please select a fruit.",
}, func() ui.Element {
    return components.Select(fruit, components.SelectProps{Invalid: true, /* ... */})
})`}
      />
      <Example
        id="invalid-example"
        demo="select/invalid"
        source={demoSrc}
        height={380}
        scroll
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the select in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support: the
        trigger and popup lay out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="select/rtl"
        source={demoSrc}
        height={380}
        scroll

      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Select</h3>
      <p>
        <code>Select(selected *ui.Signal[string], SelectProps) ui.Element</code> draws the trigger and popup choosing{" "}
        the selected value. Arrows open and move among options, Enter chooses, Escape closes. Package{" "}
        <code>selectui</code> — <code>select</code> is a Go keyword.
      </p>
      <ApiTable
        rows={[
          ["Options", "[]string", "— (legacy flat list)"],
          ["Labels", "[]string", "— (muted trailing labels)"],
          ["Groups", "[]SelectGroup", "— (overrides Options)"],
          ["Placeholder", "string", `""`],
          ["Width", "float32", "0 (fit, min 160)"],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Title", "string", `""`],
          ["AlignItemWithTrigger", "*bool", "Reserved; popup is always edge-aligned"],
        ]}
      />
      <h3>SelectItem</h3>
      <p>One choice in a group.</p>
      <ApiTable
        rows={[
          ["Label", "string", "— (shows in popup and trigger)"],
          ["Value", "string", `"" is the null choice`],
          ["Disabled", "bool", "false"],
        ]}
      />
      <h3>SelectGroup</h3>
      <p>A labelled run of items.</p>
      <ApiTable
        rows={[
          ["Label", "string", `"" (no group label)`],
          ["Items", "[]SelectItem", "—"],
          ["SeparatorBefore", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}