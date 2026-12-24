import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/contextmenu/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["submenu", "Submenu"],
  ["shortcuts", "Shortcuts"],
  ["groups", "Groups"],
  ["icons", "Icons"],
  ["checkboxes", "Checkboxes"],
  ["radio", "Radio"],
  ["destructive", "Destructive"],
  ["sides", "Sides"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Trigger({ label = "Right click here", rtl = false }: { label?: string; rtl?: boolean }) {
  return (
    <div
      dir={rtl ? "rtl" : undefined}
      className="flex aspect-video w-full max-w-xs items-center justify-center rounded-xl border border-dashed text-sm"
    >
      {label}
    </div>
  )
}

export function ContextMenuPage() {
  return (
    <DocsPage
      title="Context Menu"
      description="Displays a menu of actions triggered by a right click."
      toc={toc}
      prev={{ title: "Command", to: "/docs/components/command" }}
      next={{ title: "Data Table", to: "/docs/components/data-table" }}
    >
      <Example
        id="demo"
        demo="context-menu/demo"
        source={demoSrc}
        height={580}
        scroll
        preview={<Trigger />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
components.ContextMenu(target, open, components.ContextMenuProps{}, func() {
    components.ContextMenuItem("Profile", components.ContextMenuItemProps{}).OnClick(func() { open.Set(false) })
    components.ContextMenuItem("Billing", components.ContextMenuItemProps{}).OnClick(func() { open.Set(false) })
    components.ContextMenuItem("Team", components.ContextMenuItemProps{}).OnClick(func() { open.Set(false) })
    components.ContextMenuItem("Subscription", components.ContextMenuItemProps{}).OnClick(func() { open.Set(false) })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>ContextMenu</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.ContextMenu (target + content)
├── components.ContextMenuLabel
├── components.ContextMenuItem
├── components.ContextMenuSeparator
├── components.ContextMenuCheckItem
├── components.ContextMenuRadioItem
└── components.ContextMenuSubMenu
    └── (sub content)
        ├── components.ContextMenuItem
        └── components.ContextMenuItem`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A simple context menu with a few actions.</p>
      <Example id="basic-example" demo="context-menu/basic" source={demoSrc} height={300} scroll preview={<Trigger />} />

      <DocHeading id="submenu">Submenu</DocHeading>
      <p>
        Use <code>ContextMenuSubMenu</code> to nest secondary actions.
      </p>
      <Example id="submenu-example" demo="context-menu/submenu" source={demoSrc} height={360} scroll preview={<Trigger />} />

      <DocHeading id="shortcuts">Shortcuts</DocHeading>
      <p>
        Add a <code>Shortcut</code> to show keyboard hints.
      </p>
      <Example id="shortcuts-example" demo="context-menu/shortcuts" source={demoSrc} height={360} scroll preview={<Trigger />} />

      <DocHeading id="groups">Groups</DocHeading>
      <p>Group related actions and separate them with dividers.</p>
      <Example id="groups-example" demo="context-menu/groups" source={demoSrc} height={700} scroll preview={<Trigger />} />

      <DocHeading id="icons">Icons</DocHeading>
      <p>Combine icons with labels for quick scanning.</p>
      <Example id="icons-example" demo="context-menu/icons" source={demoSrc} height={320} scroll preview={<Trigger />} />

      <DocHeading id="checkboxes">Checkboxes</DocHeading>
      <p>
        Use <code>ContextMenuCheckItem</code> for toggles.
      </p>
      <Example id="checkboxes-example" demo="context-menu/checkboxes" source={demoSrc} height={300} scroll preview={<Trigger />} />

      <DocHeading id="radio">Radio</DocHeading>
      <p>
        Use <code>ContextMenuRadioItem</code> for exclusive choices.
      </p>
      <Example id="radio-example" demo="context-menu/radio" source={demoSrc} height={430} scroll preview={<Trigger />} />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Set <code>Destructive</code> to style the menu item as destructive.
      </p>
      <Example id="destructive-example" demo="context-menu/destructive" source={demoSrc} height={320} scroll preview={<Trigger />} />

      <DocHeading id="sides">Sides</DocHeading>
      <p>
        Use <code>Side</code> to choose where the menu opens. One corner aligns
        with the pointer, and the menu flips horizontally or vertically as needed.
      </p>
      <Example
        id="sides-example"
        demo="context-menu/sides"
        source={demoSrc}
        height={340}
        scroll
        preview={
          <div className="grid w-full max-w-sm grid-cols-2 gap-4">
            <Trigger label="Right click (top)" />
            <Trigger label="Right click (right)" />
            <Trigger label="Right click (bottom)" />
            <Trigger label="Right click (left)" />
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the menu in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the rows lead from the right.
      </p>
      <Example
        id="rtl-example"
        demo="context-menu/rtl"
        source={demoSrc}
        height={460}
        scroll
        preview={<Trigger label="انقر بزر الماوس الأيمن هنا" rtl />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See the{" "}
        <a href="https://base-ui.com/react/components/context-menu#api-reference" target="_blank" rel="noreferrer">
          Base UI
        </a>{" "}
        documentation for more information.
      </p>
    </DocsPage>
  )
}
