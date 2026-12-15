import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/menubar/demos.go?raw"

export function MenubarPage() {
  return (
    <ComponentPage
      title="Menubar"
      description="A menu bar with a set of menus, one open at a time."
      hero={{
        id: "demo",
        demo: "menubar/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="flex h-8 items-center gap-0.5 rounded-lg border p-[3px] text-sm">
            {["File", "Edit", "View"].map((m) => (
              <span key={m} className="rounded-sm px-1.5 py-0.5 font-medium">
                {m}
              </span>
            ))}
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var file, edit bool
components.Menubar(c, []components.MenubarMenu{
    {Title: "File", Open: &file, Content: func() {
        components.MenubarItem(c, "New Tab", components.MenubarItemProps{Shortcut: "⌘T"})
    }},
    {Title: "Edit", Open: &edit, Content: func() {
        components.MenubarItem(c, "Undo", components.MenubarItemProps{Shortcut: "⌘Z"})
    }},
})`}
      api={[
        {
          name: "Bar",
          description: (
            <>
              The menus on a row; opening one closes the others, as a menu bar shows one at a time.
              While a menu is open, hovering another title switches to it. The items are the Dropdown
              Menu&apos;s, re-exported.
            </>
          ),
          rows: [
            ["menus", "[]Menu", "—"],
            ["Menu.Title", "string", "—"],
            ["Menu.Open", "*bool", "—"],
            ["Menu.Content", "func()", "—"],
            ["Menu.Width", "float32", "0 (fits)"],
          ],
        },
        {
          name: "Item, CheckItem, SubMenu",
          description: (
            <>
              An action row with an icon, a right-hand shortcut, the destructive color or disabled; a
              toggling row with its check at the right; and a row that opens a panel to its right.
            </>
          ),
          rows: [
            ["ItemProps.Icon", "*ui.SVG", "nil"],
            ["ItemProps.Shortcut", "string", '""'],
            ["ItemProps.Destructive", "bool", "false"],
            ["ItemProps.Disabled", "bool", "false"],
          ],
        },
        {
          name: "Label, Separator",
          description: <>A muted heading for a group, and a rule between groups.</>,
          rows: [["text", "string", "—"]],
        },
      ]}
      prev={{ title: "Marker", to: "/docs/components/marker" }}
      next={{ title: "Message", to: "/docs/components/message" }}
    />
  )
}
