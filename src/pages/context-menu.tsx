import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/contextmenu/demos.go?raw"

export function ContextMenuPage() {
  return (
    <ComponentPage
      title="Context Menu"
      description="Displays a menu at the pointer, opened by right-clicking its target."
      hero={{
        id: "demo",
        demo: "context-menu/demo",
        source: demoSrc,
        // The menu drops below the pointer, with a submenu beside it: the
        // preview leaves room for both.
        height: 560,
        preview: (
          <div className="flex h-[140px] w-80 items-center justify-center rounded-lg border border-dashed text-sm text-muted-foreground">
            Right-click here
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open, tools bool
var bookmarks bool

components.ContextMenu(c, target, &open, components.ContextMenuProps{Width: 224}, func() {
    // An item reports its own click; close the menu when one is chosen.
    if _, chosen := components.ContextMenuItem(c, "Back", components.ContextMenuItemProps{Shortcut: "⌘["}); chosen {
        open, tools = false, false
    }
    components.ContextMenuSubMenu(c, "More Tools", &tools, func() {
        components.ContextMenuItem(c, "Save Page…", components.ContextMenuItemProps{Shortcut: "⌘S"})
        components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Destructive: true})
    })
    components.ContextMenuSeparator(c)
    if _, toggled := components.ContextMenuCheckItem(c, "Show Bookmarks", bookmarks); toggled {
        bookmarks = !bookmarks
    }
    components.ContextMenuSeparator(c)
    components.ContextMenuLabel(c, "People")
    components.ContextMenuCheckItem(c, "Pedro Duarte", true)
    components.ContextMenuCheckItem(c, "Colm Tuite", false)
})`}
      api={[
        {
          name: "Area",
          description: (
            <>
              A right click opens the menu at the pointer, wherever in the target it landed, and
              moves it there while open; a press elsewhere or Escape closes it. The items are the
              Dropdown Menu&apos;s, re-exported so a page imports one package.
            </>
          ),
          rows: [["Width", "float32", "0 (fits content, min 128)"]],
        },
        {
          name: "Item",
          description: (
            <>
              Returns the row and whether it was clicked, styled by <code>ItemProps</code>: an icon,
              a shortcut shown at the right, the destructive color, or disabled.
            </>
          ),
          rows: [
            ["Icon", "*ui.SVG", "nil"],
            ["Shortcut", "string", '""'],
            ["Destructive", "bool", "false"],
            ["Disabled", "bool", "false"],
          ],
        },
        {
          name: "CheckItem",
          description: <>A toggling row with its check at the right, and whether it was clicked.</>,
          rows: [["checked", "bool", "—"]],
        },
        {
          name: "SubMenu",
          description: (
            <>
              A row that opens <code>content</code> in a panel to its right, on hover or a click;{" "}
              <code>*open</code> is the caller&apos;s.
            </>
          ),
          rows: [["open", "*bool", "—"]],
        },
        {
          name: "Label, Separator",
          description: <>A muted heading for a group of items, and a rule between groups.</>,
          rows: [["text", "string", "—"]],
        },
      ]}
      prev={{ title: "Command", to: "/docs/components/command" }}
      next={{ title: "Data Table", to: "/docs/components/data-table" }}
    />
  )
}