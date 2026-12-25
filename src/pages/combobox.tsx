import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/combobox/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["custom-items", "Custom Items"],
  ["multiple-selection", "Multiple Selection"],
  ["basic", "Basic"],
  ["multiple", "Multiple"],
  ["clear-button", "Clear Button"],
  ["groups", "Groups"],
  ["custom", "Custom"],
  ["invalid", "Invalid"],
  ["disabled", "Disabled"],
  ["auto-highlight", "Auto Highlight"],
  ["popup", "Popup"],
  ["input-group", "Input Group"],
  ["rtl", "RTL"],
]

export function ComboboxPage() {
  return (
    <DocsPage
      title="Combobox"
      description="Autocomplete input with a list of suggestions."
      toc={toc}
      prev={{ title: "Collapsible", to: "/docs/components/collapsible" }}
      next={{ title: "Command", to: "/docs/components/command" }}
    >
      <Example
        id="demo"
        demo="combobox/demo"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`value := ui.NewSignal("")
open := ui.NewSignal(false)
state := components.ComboboxNewState()

components.Combobox(value, open, state, components.ComboboxProps{
    Options:     []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"},
    Placeholder: "Select a framework",
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        The field filters its options in place — there is no second search box. The
        parts map onto <code>ComboboxProps</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Combobox            (ComboboxInput + ComboboxContent)
├── Options / Groups           (ComboboxList / ComboboxGroup + ComboboxLabel)
├── Empty                      (ComboboxEmpty)
├── Item func(opt)          (custom ComboboxItem content)
└── ShowClear / Addon / Popup  (clear ×, InputGroupAddon, button trigger)

components.ComboboxMultiple    (ComboboxChips + ComboboxChip + ComboboxChipsInput)`}
      />

      <DocHeading id="custom-items">Custom Items</DocHeading>
      <p>
        When your items are objects, list their labels in <code>Options</code> (the{" "}
        <code>itemToStringValue</code>) and draw each row through <code>Item</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Combobox(value, open, state, components.ComboboxProps{
    Options: labels, // itemToStringValue for each item
    Item: func(label string) {
        // draw the item's own row content for this label
    },
})`}
      />

      <DocHeading id="multiple-selection">Multiple Selection</DocHeading>
      <p>
        <code>ComboboxMultiple</code> binds a <code>*ui.Signal[[]string]</code>: chosen options
        sit as removable chips, and choosing toggles membership without closing.
      </p>
      <CodeBlock
        lang="go"
        code={`values := ui.NewSignalFunc([]string(nil), slices.Equal)
components.ComboboxMultiple(values, open, state, components.ComboboxProps{
    Options: frameworks,
})`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A simple combobox with a list of frameworks.</p>
      <Example
        id="basic-example"
        demo="combobox/basic"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />

      <DocHeading id="multiple">Multiple</DocHeading>
      <p>A combobox with multiple selection using chips.</p>
      <Example
        id="multiple-example"
        demo="combobox/multiple"
        source={demoSrc}
        height={340}
        align="start"
        scroll
      />

      <DocHeading id="clear-button">Clear Button</DocHeading>
      <p>
        Set <code>ShowClear</code> to show a clear button.
      </p>
      <Example
        id="clear-example"
        demo="combobox/clear"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />

      <DocHeading id="groups">Groups</DocHeading>
      <p>
        Use <code>Groups</code> to group items under labels with separators.
      </p>
      <Example
        id="groups-example"
        demo="combobox/groups"
        source={demoSrc}
        height={420}
        align="start"
        scroll
      />

      <DocHeading id="custom">Custom</DocHeading>
      <p>
        You can render a custom row inside each item through <code>Item</code>.
      </p>
      <Example
        id="custom-example"
        demo="combobox/custom"
        source={demoSrc}
        height={420}
        align="start"
        scroll
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> to ring the field with the destructive color.
      </p>
      <Example
        id="invalid-example"
        demo="combobox/invalid"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the field and prevent interaction.
      </p>
      <Example
        id="disabled-example"
        demo="combobox/disabled"
        source={demoSrc}
        height={200}
        align="start"
        scroll
      />

      <DocHeading id="auto-highlight">Auto Highlight</DocHeading>
      <p>
        Set <code>AutoHighlight</code> to highlight the first item on filter.
      </p>
      <Example
        id="auto-highlight-example"
        demo="combobox/auto-highlight"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />

      <DocHeading id="popup">Popup</DocHeading>
      <p>
        Set <code>Popup</code> to trigger the list from a button; the search field
        moves inside the panel.
      </p>
      <Example
        id="popup-example"
        demo="combobox/popup"
        source={demoSrc}
        height={420}
        align="start"
        scroll
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        Set <code>Addon</code> to add a leading glyph inside the field, as{" "}
        <code>InputGroupAddon</code>.
      </p>
      <Example
        id="input-group-example"
        demo="combobox/input-group"
        source={demoSrc}
        height={420}
        align="start"
        scroll
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the combobox in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the field leads from the right.
      </p>
      <Example
        id="rtl-example"
        demo="combobox/rtl"
        source={demoSrc}
        height={320}
        align="start"
        scroll
      />
    </DocsPage>
  )
}
