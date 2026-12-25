import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/kbd/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["group", "Group"],
  ["button", "Button"],
  ["tooltip", "Tooltip"],
  ["input-group", "Input Group"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function KbdPage() {
  return (
    <DocsPage
      title="Kbd"
      description="Used to display textual user input from keyboard."
      toc={toc}
      prev={{ title: "Item", to: "/docs/components/item" }}
      next={{ title: "Label", to: "/docs/components/label" }}
    >
      <Example
        id="demo"
        demo="kbd/demo"
        source={demoSrc}
        height={160}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Kbd("Ctrl")`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build <code>Kbd</code> and <code>KbdGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Kbd
components.KbdGroup
├── components.Kbd
└── components.Kbd`}
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Use <code>KbdGroup</code> to group keyboard keys together.
      </p>
      <Example
        id="group-example"
        demo="kbd/group"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Use <code>Kbd</code> inside a <code>Button</code> to display a keyboard key inside a button.
      </p>
      <Example
        id="button-example"
        demo="kbd/button"
        source={demoSrc}
        height={140}
      />

      <DocHeading id="tooltip">Tooltip</DocHeading>
      <p>
        Use <code>Kbd</code> inside a <code>Tooltip</code> to display a tooltip with a keyboard key.
      </p>
      <Example
        id="tooltip-example"
        demo="kbd/tooltip"
        source={demoSrc}
        height={180}
        scroll
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        Use <code>Kbd</code> inside an <code>InputGroupAddon</code> to display a keyboard key inside an input group.
      </p>
      <Example
        id="input-group-example"
        demo="kbd/input-group"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the keys in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="kbd/rtl"
        source={demoSrc}
        height={160}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Kbd</h3>
      <p>
        <code>Kbd(label string) ui.Element</code> draws a key cap. <code>KbdWith(label, KbdProps)</code> adds{" "}
        <code>InTooltip</code> to dress the cap for a tooltip's surface.
      </p>
      <ApiTable
        rows={[
          ["label", "string", "—"],
          ["InTooltip", "bool", "false"],
        ]}
      />
      <h3>KbdGroup</h3>
      <p>
        <code>KbdGroup(content func()) ui.Element</code> groups key caps on a row with 4 between them; build{" "}
        <code>Kbd</code> and any separators inside <code>content</code>.
      </p>
    </DocsPage>
  )
}