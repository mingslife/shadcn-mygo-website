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

function Row({ label, shortcut, selected = false, disabled = false }: { label: string; shortcut?: string; selected?: boolean; disabled?: boolean }) {
  return (
    <div className={`flex items-center gap-2 rounded-sm px-2 py-1.5 text-sm ${selected ? "bg-muted" : ""} ${disabled ? "opacity-50" : ""}`}>
      <span>{label}</span>
      {shortcut && <span className="ml-auto text-xs tracking-widest text-muted-foreground">{shortcut}</span>}
    </div>
  )
}

function MenuPreview({ rtl = false }: { rtl?: boolean }) {
  const t = rtl
    ? { ph: "اكتب أمرًا أو ابحث...", sug: "اقتراحات", set: "الإعدادات", cal: "التقويم", emoji: "البحث عن الرموز التعبيرية", calc: "الآلة الحاسبة", profile: "الملف الشخصي", billing: "الفواتير", settings: "الإعدادات" }
    : { ph: "Type a command or search...", sug: "Suggestions", set: "Settings", cal: "Calendar", emoji: "Search Emoji", calc: "Calculator", profile: "Profile", billing: "Billing", settings: "Settings" }
  return (
    <div dir={rtl ? "rtl" : undefined} className="w-full max-w-sm rounded-lg border bg-background p-1 shadow-md">
      <div className="p-1 pb-0">
        <div className="flex h-8 items-center gap-2 rounded-lg border border-input/30 bg-input/30 px-2 text-sm text-muted-foreground">
          <svg className="size-4 opacity-50" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" /></svg>
          {t.ph}
        </div>
      </div>
      <div className="p-1">
        <p className="px-2 py-1.5 text-xs font-medium text-muted-foreground">{t.sug}</p>
        <Row label={t.cal} selected />
        <Row label={t.emoji} />
        <Row label={t.calc} disabled />
      </div>
      <div className="-mx-1 h-px bg-border" />
      <div className="p-1">
        <p className="px-2 py-1.5 text-xs font-medium text-muted-foreground">{t.set}</p>
        <Row label={t.profile} shortcut="⌘P" />
        <Row label={t.billing} shortcut="⌘B" />
        <Row label={t.settings} shortcut="⌘S" />
      </div>
    </div>
  )
}

function OpenButton() {
  return (
    <span className="inline-flex h-8 w-fit items-center rounded-lg border bg-background px-2.5 text-sm font-medium">
      Open Menu
    </span>
  )
}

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
        preview={<MenuPreview />}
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
        code={`state := &components.CommandState{Highlighted: -1, Chosen: -1}
components.Command(c, state, components.CommandProps{
    Placeholder: "Type a command or search...", Width: 384,
}, func() {
    components.CommandEmpty(c, "No results found.")
    components.CommandGroup(c, "Suggestions", func() {
        components.CommandItem(c, "Calendar", components.CommandItemProps{Icon: calendarIcon})
        components.CommandItem(c, "Search Emoji", components.CommandItemProps{Icon: smileIcon})
        components.CommandItem(c, "Calculator", components.CommandItemProps{Disabled: true})
    })
    components.CommandSeparator(c)
    components.CommandGroup(c, "Settings", func() {
        components.CommandItem(c, "Profile", components.CommandItemProps{Shortcut: "⌘P"})
        components.CommandItem(c, "Billing", components.CommandItemProps{Shortcut: "⌘B"})
        components.CommandItem(c, "Settings", components.CommandItemProps{Shortcut: "⌘S"})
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
        preview={<OpenButton />}
      />

      <DocHeading id="shortcuts">Shortcuts</DocHeading>
      <Example
        id="shortcuts-example"
        demo="command/shortcuts"
        source={demoSrc}
        height={440}
        align="start"
        scroll
        preview={<OpenButton />}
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
        preview={<OpenButton />}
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
        preview={<OpenButton />}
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
        preview={<MenuPreview rtl />}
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
