import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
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

function Chevron() {
  return (
    <svg viewBox="0 0 24 24" className="size-4 shrink-0 text-muted-foreground" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="m6 9 6 6 6-6" />
    </svg>
  )
}

// Trigger is the closed nova select: a 32px rounded-lg bordered button.
function Trigger({
  children,
  placeholder = false,
  disabled = false,
  invalid = false,
  className,
}: {
  children: React.ReactNode
  placeholder?: boolean
  disabled?: boolean
  invalid?: boolean
  className?: string
}) {
  return (
    <div
      className={cn(
        "flex h-8 items-center justify-between gap-1.5 rounded-lg border py-2 pr-2 pl-2.5 text-sm",
        invalid ? "border-destructive ring-[3px] ring-destructive/20" : "border-input",
        disabled && "opacity-50",
        className
      )}
    >
      <span className={cn("line-clamp-1 flex-1 text-left", placeholder ? "text-muted-foreground" : invalid ? "text-destructive" : "text-foreground")}>
        {children}
      </span>
      <Chevron />
    </div>
  )
}

function SwitchPreview({ checked = true }: { checked?: boolean }) {
  return (
    <span className={cn("relative inline-flex h-[18px] w-8 shrink-0 items-center rounded-full", checked ? "bg-primary" : "bg-input")}>
      <span className={cn("absolute size-4 rounded-full bg-background shadow transition-all", checked ? "left-[15px]" : "left-0.5")} />
    </span>
  )
}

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
        preview={<Trigger placeholder className="w-full max-w-48">Select a fruit</Trigger>}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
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
        Set <code>AlignItemWithTrigger</code> to control whether the chosen item aligns with the trigger. When{" "}
        <code>true</code> (the Base UI default), the popup positions so the selected item appears over the trigger; when{" "}
        <code>false</code>, the popup aligns to the trigger's edge.
      </p>
      <Example
        id="align-item-example"
        demo="select/align-item"
        source={demoSrc}
        height={380}
        scroll
        preview={
          <div className="flex w-full max-w-xs flex-col gap-4">
            <div className="flex items-start gap-2">
              <div className="flex grow flex-col gap-1">
                <span className="text-sm font-medium">Align Item</span>
                <span className="text-sm text-muted-foreground">Toggle to align the item with the trigger.</span>
              </div>
              <SwitchPreview checked />
            </div>
            <Trigger className="w-full">Banana</Trigger>
          </div>
        }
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
        preview={<Trigger placeholder className="w-full max-w-48">Select a fruit</Trigger>}
      />

      <DocHeading id="scrollable">Scrollable</DocHeading>
      <p>A select with many items that scrolls.</p>
      <Example
        id="scrollable-example"
        demo="select/scrollable"
        source={demoSrc}
        height={480}
        scroll
        preview={<Trigger placeholder className="w-full max-w-64">Select a timezone</Trigger>}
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
        preview={<Trigger placeholder disabled className="w-full max-w-48">Select a fruit</Trigger>}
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
        preview={
          <div className="flex w-full max-w-48 flex-col gap-1.5">
            <span className="text-sm font-medium text-destructive">Fruit</span>
            <Trigger placeholder invalid className="w-full">Select a fruit</Trigger>
            <span className="text-sm text-destructive">Please select a fruit.</span>
          </div>
        }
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
        preview={
          <div dir="rtl">
            <Trigger placeholder className="w-32">اختر فاكهة</Trigger>
          </div>
        }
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
          ["AlignItemWithTrigger", "*bool", "nil (edge-aligned)"],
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