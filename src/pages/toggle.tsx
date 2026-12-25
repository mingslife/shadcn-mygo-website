import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/toggle/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["outline", "Outline"],
  ["with-text", "With Text"],
  ["size", "Size"],
  ["disabled", "Disabled"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function TogglePage() {
  return (
    <DocsPage
      title="Toggle"
      description="A two-state button that can be either on or off."
      toc={toc}
      prev={{ title: "Toast", to: "/docs/components/toast" }}
      next={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
    >
      <Example
        id="demo"
        demo="toggle/demo"
        source={demoSrc}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`on := ui.NewSignal(false)
components.Toggle(on, "Toggle", components.ToggleProps{})`}
      />

      <DocHeading id="outline">Outline</DocHeading>
      <p>
        Use <code>Variant: components.ToggleOutline</code> for an outline style.
      </p>
      <Example
        id="outline-example"
        demo="toggle/outline"
        source={demoSrc}
      />

      <DocHeading id="with-text">With Text</DocHeading>
      <Example
        id="text-example"
        demo="toggle/text"
        source={demoSrc}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the toggle.
      </p>
      <Example
        id="sizes-example"
        demo="toggle/sizes"
        source={demoSrc}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <Example
        id="disabled-example"
        demo="toggle/disabled"
        source={demoSrc}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the toggle in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support: the
        icon moves to the reading start. <code>IconOn</code> swaps in the filled bookmark while pressed.
      </p>
      <Example
        id="rtl-example"
        demo="toggle/rtl"
        source={demoSrc}
        height={352}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Toggle</h3>
      <p>
        <code>Toggle(on *ui.Signal[bool], label string, ToggleProps) ui.Element</code> draws the button toggling{" "}
        <code>on</code>; read the signal to render the pressed state.
      </p>
      <ApiTable
        rows={[
          ["Variant", "ToggleDefault | ToggleOutline", "ToggleDefault"],
          ["Size", "ToggleSizeDefault | ToggleSizeSM | ToggleSizeLG", "ToggleSizeDefault (32px)"],
          ["Icon", "*ui.SVG", "nil"],
          ["IconOn", "*ui.SVG", "nil (icon while pressed)"],
          ["Disabled", "bool", "false"],
          ["Title", "string", `""`],
        ]}
      />
    </DocsPage>
  )
}