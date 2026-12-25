import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/collapsible/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["controlled-state", "Controlled State"],
  ["basic", "Basic"],
  ["settings-panel", "Settings Panel"],
  ["file-tree", "File Tree"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CollapsiblePage() {
  return (
    <DocsPage
      title="Collapsible"
      description="An interactive component which expands/collapses a panel."
      toc={toc}
      prev={{ title: "Code Block", to: "/docs/components/code-block" }}
      next={{ title: "Combobox", to: "/docs/components/combobox" }}
    >
      <Example
        id="demo"
        demo="collapsible/demo"
        source={demoSrc}
        height={320}
        align="start"
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
p := components.CollapsibleNew(open)
components.StyleButton(p.Trigger(), "Can I use this in my project?",
    components.ButtonProps{Variant: components.ButtonGhost})
p.Content(func() {
    ui.Text("Yes. Free to use for personal and commercial projects.")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Collapsible</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.CollapsibleNew(open)
├── p.Trigger()  (style with components.StyleButton, as render={<Button/>})
└── p.Content(fn) (the panel, growing and clipping with p.Progress())`}
      />

      <DocHeading id="controlled-state">Controlled State</DocHeading>
      <p>
        The collapsible binds to your <code>*ui.Signal[bool]</code> — the signal is the controlled
        state: the trigger flips it, and writing it opens or closes the panel.
      </p>
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
p := components.CollapsibleNew(open)
// Write to control the state from elsewhere.
open.Set(true)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <Example
        id="basic-example"
        demo="collapsible/basic"
        source={demoSrc}
        height={280}
        align="start"
      />

      <DocHeading id="settings-panel">Settings Panel</DocHeading>
      <p>Use a trigger button to reveal additional settings.</p>
      <Example
        id="settings-example"
        demo="collapsible/settings"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="file-tree">File Tree</DocHeading>
      <p>
        Use nested collapsibles to build a file tree. In a conversation, this is the
        File Tree pattern.
      </p>
      <Example
        id="file-tree-example"
        demo="collapsible/file-tree"
        source={demoSrc}
        height={660}
        align="start"
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the collapsible in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the trigger leads from the right.
      </p>
      <Example
        id="rtl-example"
        demo="collapsible/rtl"
        source={demoSrc}
        height={320}
        align="start"
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>CollapsibleNew</h3>
      <p>
        Creates the parts bound to your <code>*ui.Signal[bool]</code>; the trigger toggles it by
        click, Enter or Space.
      </p>
      <ApiTable
        rows={[
          ["open", "*ui.Signal[bool]", "—"],
          ["p.Trigger()", "ui.Element", "—"],
          ["p.Content(fn)", "ui.Element", "—"],
          ["p.Progress()", "float32", "0–1"],
        ]}
      />
      <h3>Collapsible</h3>
      <p>The simple disclosure: a label row with a turning chevron and the panel below.</p>
      <ApiTable
        rows={[
          ["open", "*ui.Signal[bool]", "—"],
          ["label", "string", "—"],
          ["content", "func()", "—"],
        ]}
      />
    </DocsPage>
  )
}
