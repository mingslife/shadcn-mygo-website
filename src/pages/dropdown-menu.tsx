import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/dropdownmenu/demos.go?raw"

export function DropdownMenuPage() {
  return (
    <ComponentPage
      title="Dropdown Menu"
      description="Displays a menu to the user, anchored to a trigger button."
      hero={{
        id: "demo",
        demo: "dropdown-menu/demo",
        source: demoSrc,
        height: 380,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Open Menu</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open, tools bool
components.DropdownMenu(c, trigger, &open, components.DropdownMenuProps{Width: 200}, func() {
    components.DropdownMenuLabel(c, "My Account")
    components.DropdownMenuSeparator(c)
    if _, chosen := components.DropdownMenuItem(c, "Profile", components.DropdownMenuItemProps{Icon: icon, Shortcut: "⌘P"}); chosen {
        open = false
    }
    components.DropdownMenuSubMenu(c, "More Tools", &tools, func() {
        components.DropdownMenuItem(c, "Save Page…", components.DropdownMenuItemProps{Shortcut: "⌘S"})
    })
})`}
      sections={[
        {
          id: "icons",
          title: "With Icons",
          demo: "dropdown-menu/icons",
          source: demoSrc,
          height: 320,
          preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Edit</button>,
        },
      ]}
      api={[
        {
          name: "Item",
          description: (
            <>
              Returns the row and whether it was clicked, styled by <code>ItemProps</code>.{" "}
              <code>CheckItem</code> shows its check at the right, and <code>SubMenu</code> opens its
              items in a panel to the row&apos;s right.
            </>
          ),
          rows: [
            ["label", "string", "—"],
            ["Icon", "*ui.SVG", "nil"],
            ["Shortcut", "string", '""'],
            ["Destructive", "bool", "false"],
            ["Disabled", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Drawer", to: "/docs/components/drawer" }}
      next={{ title: "Empty", to: "/docs/components/empty" }}
    />
  )
}