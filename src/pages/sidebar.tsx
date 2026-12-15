import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/sidebar/demos.go?raw"

export function SidebarPage() {
  return (
    <ComponentPage
      title="Sidebar"
      description="A composable, collapsible sidebar for an application's navigation."
      hero={{
        id: "demo",
        demo: "sidebar/demo",
        source: demoSrc,
        height: 560,
        preview: (
          <div className="flex h-72 w-[600px] overflow-hidden rounded-lg border">
            <div className="w-60 border-r bg-[#fafafa] p-2 text-sm dark:bg-[#262626]">
              <div className="mb-2 flex items-center gap-2 px-1">
                <div className="size-7 rounded-md bg-foreground" />
                <div>
                  <p className="font-semibold leading-tight">Acme Inc</p>
                  <p className="text-xs text-muted-foreground">Enterprise</p>
                </div>
              </div>
              <p className="px-2 py-1 text-xs font-medium text-muted-foreground">Platform</p>
              <p className="px-2 py-1.5">Playground</p>
              <div className="ml-4 border-l pl-3 text-muted-foreground">
                <p className="py-1">History</p>
                <p className="py-1">Starred</p>
              </div>
              <p className="px-2 py-1.5">Models</p>
            </div>
            <div className="flex-1 p-4">
              <p className="text-sm text-muted-foreground">Building Your Application › Data Fetching</p>
              <div className="mt-4 h-24 rounded-xl bg-muted/50" />
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var collapsed, playground bool
components.Sidebar(c, components.SidebarProps{Collapsed: &collapsed}, func() {
    components.SidebarHeader(c, func() { /* the app switcher: logo, name, plan */ })
    components.SidebarContent(c, func() {
        components.SidebarGroup(c, "Platform", func() {
            components.SidebarItem(c, "Playground", components.SidebarItemProps{
                Icon: terminal, Collapsed: &collapsed, Expanded: &playground,
            })
            if playground && !collapsed {
                components.SidebarSub(c, func() { components.SidebarSubItem(c, "History", false) })
            }
        }, &collapsed)
    })
    components.SidebarFooter(c, func() { /* the account button */ })
})
// Beside it, the content header's trigger folds the column:
components.SidebarTrigger(c, components.SidebarProps{Collapsed: &collapsed})`}
      api={[
        {
          name: "Sidebar",
          description: (
            <>
              The column on its own <code>Sidebar</code> surface, 240 wide by default, which folds to
              a 48 wide rail when <code>Collapsed</code> is set and its flag true. The width animates
              over 200 ms.
            </>
          ),
          rows: [
            ["Width", "float32", "240"],
            ["Collapsed", "*bool", "nil (always open)"],
          ],
        },
        {
          name: "Header, Content, Footer",
          description: (
            <>
              The three blocks of the column: a header, the scrolling middle, and a footer for the
              account button.
            </>
          ),
          rows: [["content", "func()", "—"]],
        },
        {
          name: "HeaderBar",
          description: (
            <>
              The header row shadcn puts at the top: the app&apos;s title, which goes when the sidebar
              folds, the fold control at its end, and content between them.
            </>
          ),
          rows: [
            ["p", "Props", "—"],
            ["title", "string", "—"],
            ["content", "func()", "nil"],
          ],
        },
        {
          name: "Group",
          description: <>A titled section of menu buttons; with no title it is just the list.</>,
          rows: [
            ["title", "string", "—"],
            ["content", "func()", "—"],
          ],
        },
        {
          name: "Item, Sub, SubItem",
          description: (
            <>
              A menu button: an icon, a label and the active fill. <code>Expanded</code> makes it a
              collapsible parent: a chevron that a click toggles; build the <code>Sub</code> list (a
              guide line with <code>SubItem</code> rows) while the flag is true. Folded, the button
              paints the icon alone and keeps its name for assistive technology.
            </>
          ),
          rows: [
            ["label", "string", "—"],
            ["ItemProps.Icon", "*ui.SVG", "nil"],
            ["ItemProps.Active", "bool", "false"],
            ["ItemProps.Collapsed", "*bool", "nil"],
            ["ItemProps.Expanded", "*bool", "nil (no chevron)"],
          ],
        },
        {
          name: "Trigger, Fold",
          description: (
            <>
              The panel-left button for the content&apos;s header, and the chevron for the sidebar&apos;s
              own header: each folds and unfolds the column and reports a click.
            </>
          ),
          rows: [["p", "Props", "—"]],
        },
        {
          name: "Separator",
          description: <>The rule between groups.</>,
          rows: [["—", "—", "—"]],
        },
      ]}
      prev={{ title: "Sheet", to: "/docs/components/sheet" }}
      next={{ title: "Skeleton", to: "/docs/components/skeleton" }}
    />
  )
}
