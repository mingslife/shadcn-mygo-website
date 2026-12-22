import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/navigationmenu/demos.go?raw"

export function NavigationMenuPage() {
  return (
    <ComponentPage
      title="Navigation Menu"
      description="A collection of links for navigating websites."
      hero={{
        id: "demo",
        demo: "navigation-menu/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="flex items-center gap-1 text-sm">
            {["Docs", "Guides", "Blog"].map((m) => (
              <span key={m} className="rounded-lg px-2.5 py-1.5 font-medium">
                {m}
              </span>
            ))}
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var docs bool
components.NavigationMenu(c, []components.NavigationMenuItem{
    {Label: "Docs", Open: &docs, Panel: func() {
        components.NavigationMenuColumn(c, "Getting started", func() {
            components.NavigationMenuLink(c, icon, "Introduction", "Run your first app.")
        })
    }},
    {Label: "Blog"},   // a plain link, which reports its click
})`}
      api={[
        {
          name: "Menu",
          description: (
            <>
              The bar; an entry with a panel opens it below on a click, one at a time, and a press
              elsewhere or Escape closes it. While a panel is open, hovering another entry with one
              switches to it. A plain entry reports its click instead.
            </>
          ),
          rows: [
            ["items", "[]Item", "—"],
            ["Item.Label", "string", "—"],
            ["Item.Open", "*bool", "—"],
            ["Item.Panel", "func()", "nil"],
            ["Item.Active", "bool", "false"],
          ],
        },
        {
          name: "Link",
          description: (
            <>
              One entry of a panel: an icon, a title and a muted line under it. It reports whether it
              was clicked.
            </>
          ),
          rows: [
            ["icon", "*ui.SVG", "nil"],
            ["title, description", "string", "—"],
          ],
        },
        {
          name: "Column",
          description: <>A titled group of links inside a panel, as a column of the menu.</>,
          rows: [
            ["title", "string", "—"],
            ["content", "func()", "—"],
          ],
        },
      ]}
      prev={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
      next={{ title: "Pagination", to: "/docs/components/pagination" }}
    />
  )
}
