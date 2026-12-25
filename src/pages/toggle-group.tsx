import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/togglegroup/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["outline", "Outline"],
  ["size", "Size"],
  ["spacing", "Spacing"],
  ["vertical", "Vertical"],
  ["disabled", "Disabled"],
  ["custom", "Custom"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
  ["changelog", "Changelog"],
]

export function ToggleGroupPage() {
  return (
    <DocsPage
      title="Toggle Group"
      description="A set of two-state buttons that can be toggled on or off."
      toc={toc}
      prev={{ title: "Toggle", to: "/docs/components/toggle" }}
      next={{ title: "Tooltip", to: "/docs/components/tooltip" }}
    >
      <Example
        id="demo"
        demo="toggle-group/demo"
        source={demoSrc}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`bold, italic, underline := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
components.ToggleGroup(components.ToggleGroupProps{}, func() {
    components.ToggleGroupItem(bold, "", boldIcon).Label("Toggle bold")
    components.ToggleGroupItem(italic, "", italicIcon).Label("Toggle italic")
    components.ToggleGroupItem(underline, "", underlineIcon).Label("Toggle underline")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>ToggleGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.ToggleGroup
├── components.ToggleGroupItem
└── components.ToggleGroupItem`}
      />
      <p>
        Items toggle their own signals. For single selection, derive each item&apos;s signal from one selected
        value and update it in the item&apos;s click handler.
      </p>

      <DocHeading id="outline">Outline</DocHeading>
      <p>
        Use <code>Variant: components.ToggleOutline</code> for an outline style.
      </p>
      <Example
        id="outline-example"
        demo="toggle-group/outline"
        source={demoSrc}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the toggle group.
      </p>
      <Example
        id="sizes-example"
        demo="toggle-group/sizes"
        source={demoSrc}
      />

      <DocHeading id="spacing">Spacing</DocHeading>
      <p>
        Use <code>Spacing</code> to set the gap between items in 4px units (default 2). <code>0</code> joins the items
        into one connected strip.
      </p>
      <Example
        id="spacing-example"
        demo="toggle-group/spacing"
        source={demoSrc}
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Use <code>Orientation: components.ToggleGroupVertical</code> for vertical toggle groups.
      </p>
      <Example
        id="vertical-example"
        demo="toggle-group/vertical"
        source={demoSrc}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> on the group to fade every item.
      </p>
      <Example
        id="disabled-example"
        demo="toggle-group/disabled"
        source={demoSrc}
      />

      <DocHeading id="custom">Custom</DocHeading>
      <p>
        A custom toggle group: <code>ToggleGroupItemContent</code> builds any content inside the styled item — here
        font-weight specimens beneath a field label.
      </p>
      <Example
        id="custom-example"
        demo="toggle-group/font-weight"
        source={demoSrc}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the group in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="toggle-group/rtl"
        source={demoSrc}
        height={352}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ToggleGroup</h3>
      <p>
        <code>ToggleGroup(ToggleGroupProps, content func()) ui.Element</code> lays the items built in content with
        the shared variant, size and spacing.
      </p>
      <ApiTable
        rows={[
          ["Variant", "ToggleDefault | ToggleOutline", "ToggleDefault"],
          ["Size", "ToggleSizeDefault | ToggleSizeSM | ToggleSizeLG", "ToggleSizeDefault (32px)"],
          ["Spacing", "*int (4px units)", "nil (2 = 8px); 0 connects"],
          ["Orientation", "Horizontal | Vertical", "Horizontal"],
          ["Disabled", "bool", "false"],
        ]}
      />
      <h3>ToggleGroupItem / ToggleGroupItemContent</h3>
      <p>
        <code>ToggleGroupItem(on *ui.Signal[bool], label string, icon *ui.SVG)</code> draws one toggle;{" "}
        <code>ToggleGroupItemContent(on, content func())</code> takes custom content. Use <code>.Label(...)</code>
        to provide an accessible name for icon-only items.
      </p>

      <DocHeading id="changelog">Changelog</DocHeading>
      <h3>2026-05-17 Default Spacing</h3>
      <p>
        Changed the default <code>Spacing</code> from <code>0</code> to <code>2</code> so toggle groups render with
        space between items by default. Use a spacing of <code>0</code> for connected items.
      </p>
    </DocsPage>
  )
}