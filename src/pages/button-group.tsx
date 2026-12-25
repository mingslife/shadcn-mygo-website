import { CodeBlock } from "@/components/code-block"
import { Example } from "@/components/example"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import demoSrc from "@catalog/buttongroup/demo.go?raw"
import orientationSrc from "@catalog/buttongroup/orientation.go?raw"
import sizeSrc from "@catalog/buttongroup/size.go?raw"
import nestedSrc from "@catalog/buttongroup/nested.go?raw"
import separatorSrc from "@catalog/buttongroup/separator.go?raw"
import splitSrc from "@catalog/buttongroup/split.go?raw"
import inputSrc from "@catalog/buttongroup/input.go?raw"
import inputGroupSrc from "@catalog/buttongroup/inputgroup.go?raw"
import dropdownSrc from "@catalog/buttongroup/dropdown.go?raw"
import selectSrc from "@catalog/buttongroup/select.go?raw"
import popoverSrc from "@catalog/buttongroup/popover.go?raw"
import rtlSrc from "@catalog/buttongroup/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["accessibility", "Accessibility"],
  ["buttongroup-vs-togglegroup", "ButtonGroup vs ToggleGroup"],
  ["orientation", "Orientation"],
  ["size", "Size"],
  ["nested", "Nested"],
  ["separator", "Separator"],
  ["split", "Split"],
  ["input", "Input"],
  ["input-group", "Input Group"],
  ["dropdown-menu", "Dropdown Menu"],
  ["select", "Select"],
  ["popover", "Popover"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function ButtonGroupPage() {
  return (
    <DocsPage
      title="Button Group"
      description="A container that groups related buttons together with consistent styling."
      toc={toc}
      prev={{ title: "Button", to: "/docs/components/button" }}
      next={{ title: "Calendar", to: "/docs/components/calendar" }}
    >
      <Example
        id="demo"
        demo="button-group/demo"
        source={demoSrc}
        height={500}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func view() {
    items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)} // true = Outline
    components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
        components.ButtonGroupStyleItem(components.Button("Button 1", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, items)
        components.ButtonGroupStyleItem(components.Button("Button 2", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
    })
}`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        The group is declared up front: one <code>components.ButtonGroupItem</code> per child, then
        the children in the same order, each wrapped with{" "}
        <code>components.ButtonGroupStyleItem</code>.
      </p>
      <CodeBlock
        lang="text"
        code={`ButtonGroup
├── Button or Input
├── ButtonGroupSeparator
└── ButtonGroupText`}
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <ul>
        <li>The group is exposed with the group role.</li>
        <li>Use Tab to navigate between the buttons in the group.</li>
        <li>
          Set <code>Props.Title</code> to label the group (aria-label).
        </li>
      </ul>
      <CodeBlock
        lang="go"
        code={`components.ButtonGroup(components.ButtonGroupProps{
	Items: items, Title: "Button group",
}, func() { /* ... */ })`}
      />

      <DocHeading id="buttongroup-vs-togglegroup">ButtonGroup vs ToggleGroup</DocHeading>
      <ul>
        <li>
          Use <code>ButtonGroup</code> when you want to group buttons that perform an action.
        </li>
        <li>
          Use <a href="/docs/components/toggle-group">ToggleGroup</a> when you want to group
          buttons that toggle a state.
        </li>
      </ul>

      <DocHeading id="orientation">Orientation</DocHeading>
      <p>
        Set <code>Props.Orientation</code> to change the button group layout.
      </p>
      <Example
        id="orientation-example"
        demo="button-group/orientation"
        source={orientationSrc}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Control the size of buttons using the <code>Size</code> field on individual buttons.
      </p>
      <Example
        id="size-example"
        demo="button-group/size"
        source={sizeSrc}
        height={240}
      />

      <DocHeading id="nested">Nested</DocHeading>
      <p>Nest groups to create button groups with spacing.</p>
      <Example
        id="nested-example"
        demo="button-group/nested"
        source={nestedSrc}
      />

      <DocHeading id="separator">Separator</DocHeading>
      <p>
        <code>components.ButtonGroupSeparator</code> visually divides buttons within a group.
        Buttons with variant <code>Outline</code> do not need a separator since they have a
        border; for other variants a separator is recommended.
      </p>
      <Example
        id="separator-example"
        demo="button-group/separator"
        source={separatorSrc}
      />

      <DocHeading id="split">Split</DocHeading>
      <p>Create a split button group by adding two buttons separated by a separator.</p>
      <Example
        id="split-example"
        demo="button-group/split"
        source={splitSrc}
      />

      <DocHeading id="input">Input</DocHeading>
      <p>Wrap an input with buttons.</p>
      <Example
        id="input-example"
        demo="button-group/input"
        source={inputSrc}
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>Wrap an input group to create complex input layouts.</p>
      <Example
        id="input-group-example"
        demo="button-group/input-group"
        source={inputGroupSrc}
      />

      <DocHeading id="dropdown-menu">Dropdown Menu</DocHeading>
      <p>Create a split button group with a dropdown menu.</p>
      <Example
        id="dropdown-menu-example"
        demo="button-group/dropdown"
        source={dropdownSrc}
        height={520}
      />

      <DocHeading id="select">Select</DocHeading>
      <p>Pair with a select.</p>
      <Example
        id="select-example"
        demo="button-group/select"
        source={selectSrc}
        height={260}
      />

      <DocHeading id="popover">Popover</DocHeading>
      <p>Use with a popover.</p>
      <Example
        id="popover-example"
        demo="button-group/popover"
        source={popoverSrc}
        height={480}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the group in <code>direction.Provider</code> with <code>direction.RightToLeft</code>;
        the submenu opens to the left, as the reading goes.
      </p>
      <Example
        id="rtl-example"
        demo="button-group/rtl"
        source={rtlSrc}
        height={500}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ButtonGroup</h3>
      <p>
        A container that groups related buttons together with consistent styling. Declare one{" "}
        <code>Item</code> per child (<code>ButtonGroupButton(bordered)</code>,{" "}
        <code>ButtonGroupTextItem</code> or <code>ButtonGroupGroupItem</code>), then wrap each
        child with <code>ButtonGroupStyleItem</code> to apply the corner and seam rules.
      </p>
      <ApiTable
        rows={[
          ["Orientation", "Horizontal | Vertical", "Horizontal"],
          ["Items", "[]Item", "nil"],
          ["Title", "string", '""'],
        ]}
      />
      <CodeBlock
        lang="go"
        code={`components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
	components.ButtonGroupStyleItem(components.Button("Button 1", components.ButtonProps{}), 0, components.ButtonGroupHorizontal, items)
	components.ButtonGroupStyleItem(components.Button("Button 2", components.ButtonProps{}), 1, components.ButtonGroupHorizontal, items)
})`}
      />
      <p>Nest multiple groups to create complex layouts with spacing:</p>
      <CodeBlock
        lang="go"
        code={`components.ButtonGroup(components.ButtonGroupProps{
	Items: []components.ButtonGroupItem{
		{Kind: components.ButtonGroupGroupItem},
		{Kind: components.ButtonGroupGroupItem},
	},
}, func() { /* nested groups */ })`}
      />
      <h3>ButtonGroupSeparator</h3>
      <p>A rule visually dividing buttons within a group.</p>
      <ApiTable
        rows={[["orientation", "Horizontal | Vertical", "Vertical (pass Vertical in a row)"]]}
      />
      <CodeBlock
        lang="go"
        code={`components.ButtonGroupSeparator(components.ButtonGroupVertical)`}
      />
      <h3>ButtonGroupText</h3>
      <p>A muted, bordered box displaying text within a button group.</p>
      <CodeBlock
        lang="go"
        code={`components.ButtonGroupStyleItem(components.ButtonGroupText("https://"), 0, components.ButtonGroupHorizontal, items)`}
      />
    </DocsPage>
  )
}