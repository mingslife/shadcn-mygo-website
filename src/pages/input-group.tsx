import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/inputgroup/demos.go?raw"

function exampleSource(name: string) {
  const start = demoSrc.indexOf(`func ${name}(`)
  const end = demoSrc.indexOf("\nfunc ", start + 1)
  return start < 0 ? demoSrc : `// Excerpt from catalog/inputgroup/demos.go\n${demoSrc.slice(start, end < 0 ? undefined : end).trim()}`
}

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["align", "Align"],
  ["icon", "Icon"],
  ["text", "Text"],
  ["button", "Button"],
  ["kbd", "Kbd"],
  ["dropdown", "Dropdown"],
  ["spinner", "Spinner"],
  ["textarea", "Textarea"],
  ["custom-input", "Custom Input"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function InputGroupPage() {
  return (
    <DocsPage
      title="Input Group"
      description="Add addons, buttons, and helper content to inputs."
      toc={toc}
      prev={{ title: "Input", to: "/docs/components/input" }}
      next={{ title: "Input OTP", to: "/docs/components/input-otp" }}
    >
      <Example
        id="demo"
        demo="input-group/demo"
        source={exampleSource("Demo")}
        height={416}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`query := ui.NewSignal("")
components.InputGroup(query, components.InputGroupProps{
    Placeholder: "Search...",
    Start:       func() { components.InputGroupIcon(searchIcon) },
})`}
      />
      <p>To bind a <code>Field</code> label and description, return the actual control, not the group shell:</p>
      <CodeBlock lang="go" code={`components.Field(components.FieldProps{Label: "Search"}, func() ui.Element {
    var control ui.Element
    components.InputGroup(query, components.InputGroupProps{
        Control: &control, Placeholder: "Search...",
    })
    return control
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>InputGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.InputGroup
├── field (single-line, or Textarea: true)
├── Start / End         (inline addons)
├── BlockStart / BlockEnd (header / footer addons)
├── components.InputGroupText / InputGroupIcon
└── components.Button (inside an addon)`}
      />

      <DocHeading id="align">Align</DocHeading>
      <p>
        Use the <code>Start</code>, <code>End</code>, <code>BlockStart</code> and <code>BlockEnd</code> props to position
        addons relative to the field, as the web component's <code>align</code>. MyGo builds these in visual
        order, so an interactive <code>Start</code> addon is reached before the field by Tab. Unlike the
        web component, clicking non-interactive addon content does not focus the field.
      </p>

      <h3>inline-start</h3>
      <p>
        <code>Start</code> positions the addon at the start of the input.
      </p>
      <Example
        id="inline-start-example"
        demo="input-group/inline-start"
        source={exampleSource("InlineStart")}
        height={192}
      />

      <h3>inline-end</h3>
      <p>
        <code>End</code> positions the addon at the end of the input.
      </p>
      <Example
        id="inline-end-example"
        demo="input-group/inline-end"
        source={exampleSource("InlineEnd")}
        height={192}
      />

      <h3>block-start</h3>
      <p>
        <code>BlockStart</code> positions a header above the field.
      </p>
      <Example
        id="block-start-example"
        demo="input-group/block-start"
        source={exampleSource("BlockStart")}
        height={384}
        scroll
      />

      <h3>block-end</h3>
      <p>
        <code>BlockEnd</code> positions a footer below the field.
      </p>
      <Example
        id="block-end-example"
        demo="input-group/block-end"
        source={exampleSource("BlockEnd")}
        height={420}
        scroll
      />

      <DocHeading id="icon">Icon</DocHeading>
      <p>
        Use <code>InputGroupIcon</code> inside <code>Start</code> or <code>End</code> to add icons.
      </p>
      <Example
        id="icon-example"
        demo="input-group/icon"
        source={exampleSource("Icon")}
        height={320}
        scroll
      />

      <DocHeading id="text">Text</DocHeading>
      <p>
        Use <code>InputGroupText</code> to add text alongside the field.
      </p>
      <Example
        id="text-example"
        demo="input-group/text"
        source={exampleSource("Text")}
        height={320}
        scroll
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Place a <code>Button</code> inside an addon for copy, favorite or search actions.
      </p>
      <Example
        id="button-example"
        demo="input-group/button"
        source={exampleSource("Button")}
        height={288}
        scroll
      />

      <DocHeading id="kbd">Kbd</DocHeading>
      <p>
        Use <code>Kbd</code> inside an addon to show keyboard shortcuts.
      </p>
      <Example
        id="kbd-example"
        demo="input-group/kbd"
        source={exampleSource("Kbd")}
        height={160}
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>
        Use <code>DropdownMenu</code> with a button addon for overflow menus.
      </p>
      <Example
        id="dropdown-example"
        demo="input-group/dropdown"
        source={exampleSource("Dropdown")}
        height={224}
        scroll
      />

      <DocHeading id="spinner">Spinner</DocHeading>
      <p>
        Use <code>Spinner</code> inside an addon to show loading states.
      </p>
      <Example
        id="spinner-example"
        demo="input-group/spinner"
        source={exampleSource("Spinner")}
        height={320}
        scroll
      />

      <DocHeading id="textarea">Textarea</DocHeading>
      <p>
        Set <code>Textarea</code> to swap the field for a growing multi-line one; pair it with{" "}
        <code>BlockStart</code> and <code>BlockEnd</code> for headers and footers.
      </p>
      <Example
        id="textarea-example"
        demo="input-group/textarea"
        source={exampleSource("Textarea")}
        height={384}
        scroll
      />

      <DocHeading id="custom-input">Custom Input</DocHeading>
      <p>
        Use <code>inputgroup.Custom</code> to supply a control. Return the focusable element from the callback;
        give it a transparent background, no border and no own focus ring. The group uses that element's
        focus state. Set <code>Textarea</code> for a multiline layout. Unlike the web API, no data slot is needed.
      </p>
      <Example
        id="custom-example"
        demo="input-group/custom"
        source={exampleSource("Custom")}
        height={224}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the groups in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="input-group/rtl"
        source={exampleSource("RTL")}
        height={480}
        scroll
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>InputGroup</h3>
      <p>
        <code>InputGroup(value *ui.Signal[string], p InputGroupProps) ui.Element</code> draws the bordered group around the
        field; the focus ring wraps the whole group.
      </p>
      <ApiTable
        rows={[
          ["value", "*ui.Signal[string]", "—"],
          ["Width", "float32", "0 (fills)"],
          ["Placeholder", "string", `""`],
          ["Start, End", "func()", "nil"],
          ["BlockStart, BlockEnd", "func()", "nil"],
          ["BlockStartBorder, BlockEndBorder", "bool", "false"],
          ["Textarea", "bool", "false"],
          ["MinHeight", "float32", "64"],
          ["Mono", "bool", "false"],
          ["Password", "bool", "false"],
          ["Radius", "float32", "theme"],
          ["Disabled", "bool (field and addons)", "false"],
          ["Invalid", "bool (including accessibility state)", "false"],
          ["Control", "*ui.Element (current-frame field)", "nil"],
        ]}
      />
      <h3>Custom control and time input</h3>
      <p>These are available from <code>github.com/mingslife/shadcn-mygo/components/inputgroup</code>.</p>
      <ApiTable
        rows={[
          ["Custom(p, control)", "Props, func() ui.Element", "—"],
          ["InputGroupTime(tm, p)", "*ui.Signal[time.Time], Props", "—"],
        ]}
      />
      <p>
        <code>Custom</code> uses the layout, disabled and invalid props; configure the supplied control itself
        for placeholder and other field-specific behavior. <code>InputGroupTime</code> edits hours and minutes,
        retaining the original seconds.
      </p>
      <h3>InputGroupText / InputGroupIcon</h3>
      <p>Muted addon content: 14px text or a 16px glyph.</p>
      <ApiTable
        rows={[
          ["InputGroupText(text)", "string", "—"],
          ["InputGroupIcon(svg)", "*ui.SVG", "—"],
        ]}
      />
    </DocsPage>
  )
}