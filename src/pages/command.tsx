import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/command/demos.go?raw"

const toc: TocItem[] = [
  ["about", "About"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["shortcuts", "Shortcuts"],
  ["groups", "Groups"],
  ["scrollable", "Scrollable"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CommandPage() {
  return (
    <DocsPage
      title="Command"
      description="Command menu for search and quick actions."
      toc={toc}
      prev={{ title: "Combobox", to: "/docs/components/combobox" }}
      next={{ title: "Context Menu", to: "/docs/components/context-menu" }}
    >
      <Example
        id="demo"
        demo="command/demo"
        source={demoSrc}
        height={392}
        align="start"
        scroll
      />

      <DocHeading id="about">About</DocHeading>
      <p>
        The Command draws natively through MyGo, in the shape of the{" "}
        <a href="https://github.com/dip/cmdk" target="_blank" rel="noreferrer">cmdk</a>{" "}
        component the shadcn/ui version wraps: type to filter, walk the items with
        the arrow keys, and choose with Enter.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`state := components.CommandNewState()
components.Command(state, components.CommandProps{
    Placeholder: "Type a command or search...", Width: 384,
}, func() {
    components.CommandEmpty("No results found.")
    components.CommandGroup("Suggestions", func() {
        components.CommandItem("Calendar", components.CommandItemProps{Icon: calendarIcon})
        components.CommandItem("Search Emoji", components.CommandItemProps{Icon: smileIcon})
        components.CommandItem("Calculator", components.CommandItemProps{Disabled: true})
    })
    components.CommandSeparator()
    components.CommandGroup("Settings", func() {
        components.CommandItem("Profile", components.CommandItemProps{Shortcut: "⌘P"})
        components.CommandItem("Billing", components.CommandItemProps{Shortcut: "⌘B"})
        components.CommandItem("Settings", components.CommandItemProps{Shortcut: "⌘S"})
    })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Command</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Command
├── (search input, built in)
└── (the list, built in)
    ├── components.CommandEmpty
    ├── components.CommandGroup
    │   ├── components.CommandItem
    │   └── components.CommandItem
    ├── components.CommandSeparator
    └── components.CommandGroup
        ├── components.CommandItem
        └── components.CommandItem`}
      />
      <p>
        The arrow keys walk the enabled items across groups — disabled rows are
        skipped — and Enter sets <code>State.Chosen</code>; read it and set it back
        to -1 once handled. Typing re-highlights the first match, as cmdk does.
      </p>

      <DocHeading id="basic">Basic</DocHeading>
      <p>A simple command menu in a dialog.</p>
      <Example
        id="basic-example"
        demo="command/basic"
        source={demoSrc}
        height={440}
        align="start"
        scroll
      />

      <DocHeading id="shortcuts">Shortcuts</DocHeading>
      <Example
        id="shortcuts-example"
        demo="command/shortcuts"
        source={demoSrc}
        height={440}
        align="start"
        scroll
      />

      <DocHeading id="groups">Groups</DocHeading>
      <p>A command menu with groups, icons and separators.</p>
      <Example
        id="groups-example"
        demo="command/groups"
        source={demoSrc}
        height={440}
        align="start"
        scroll
      />

      <DocHeading id="scrollable">Scrollable</DocHeading>
      <p>Scrollable command menu with multiple items.</p>
      <Example
        id="scrollable-example"
        demo="command/scrollable"
        source={demoSrc}
        height={440}
        align="start"
        scroll
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the palette in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the rows lead from the right.
      </p>
      <Example
        id="rtl-example"
        demo="command/rtl"
        source={demoSrc}
        height={392}
        align="start"
        scroll
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See the{" "}
        <a href="https://github.com/dip/cmdk" target="_blank" rel="noreferrer">cmdk</a>{" "}
        documentation for the interaction model this follows.
      </p>
    </DocsPage>
  )
}
