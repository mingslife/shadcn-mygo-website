import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/sidebar/demos.go?raw"
import rtlSrc from "@catalog/sidebar/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["structure", "Structure"],
  ["sidebar-provider", "SidebarProvider"],
  ["sidebar", "Sidebar"],
  ["use-sidebar", "useSidebar"],
  ["sidebar-header", "SidebarHeader"],
  ["sidebar-footer", "SidebarFooter"],
  ["sidebar-content", "SidebarContent"],
  ["sidebar-group", "SidebarGroup"],
  ["sidebar-menu", "SidebarMenu"],
  ["sidebar-menu-button", "SidebarMenuButton"],
  ["sidebar-menu-action", "SidebarMenuAction"],
  ["sidebar-menu-sub", "SidebarMenuSub"],
  ["sidebar-menu-badge", "SidebarMenuBadge"],
  ["sidebar-menu-skeleton", "SidebarMenuSkeleton"],
  ["sidebar-trigger", "SidebarTrigger"],
  ["sidebar-rail", "SidebarRail"],
  ["controlled-sidebar", "Controlled Sidebar"],
  ["theming", "Theming"],
  ["styling", "Styling"],
  ["rtl", "RTL"],
  ["changelog", "Changelog"],
]

function SidebarPreview() {
  return (
    <div className="flex h-full w-full overflow-hidden rounded-lg border">
      <div className="w-60 shrink-0 border-r bg-muted/40 p-2 text-sm">
        <div className="mb-2 flex items-center gap-2 px-1">
          <div className="size-8 rounded-md bg-foreground" />
          <div><p className="font-medium leading-tight">Acme Inc</p><p className="text-xs text-muted-foreground">Enterprise</p></div>
        </div>
        <p className="px-2 py-1 text-xs font-medium text-muted-foreground">Platform</p>
        <p className="px-2 py-1.5">Playground</p>
        <div className="ml-4 border-l pl-3 text-muted-foreground"><p className="py-1">History</p><p className="py-1">Starred</p><p className="py-1">Settings</p></div>
        <p className="px-2 py-1.5">Models</p>
        <p className="px-2 py-1.5">Documentation</p>
        <p className="px-2 py-1.5">Settings</p>
      </div>
      <div className="flex-1 p-4"><div className="h-full rounded-xl bg-muted/50" /></div>
    </div>
  )
}

export function SidebarPage() {
  return (
    <DocsPage
      title="Sidebar"
      description="A composable, themeable and customizable sidebar component."
      toc={toc}
      prev={{ title: "Sheet", to: "/docs/components/sheet" }}
      next={{ title: "Skeleton", to: "/docs/components/skeleton" }}
    >
      <Example id="demo" demo="sidebar/demo" source={demoSrc} height={560} scroll preview={<div className="absolute inset-0"><SidebarPreview /></div>} />
      <p className="text-center text-sm text-muted-foreground">A sidebar that collapses to icons.</p>
      <p>Build application navigation from composable, themeable sidebar sections and menu items.</p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill))
collapsed := ui.NewSignal(false)
props := components.SidebarProps{Collapsed: collapsed}
components.SidebarShortcut(props)
root.Children(func() {
    components.Sidebar(props, func() {
        components.SidebarHeader(func() { /* workspace */ })
        components.SidebarContent(func() {
            components.SidebarGroup("Application", func() {
                components.SidebarItem("Home", components.SidebarItemProps{Collapsed: collapsed})
            }, collapsed)
        })
        components.SidebarFooter(func() { /* account */ })
    })
    ui.Column().Style(s.Grow(1)).Children(func() {
        components.SidebarTrigger(props)
        // Main content
    })
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <CodeBlock lang="text" code={`Row
├── Sidebar
│   ├── SidebarHeader
│   ├── SidebarContent
│   │   └── SidebarGroup
│   │       ├── SidebarItem
│   │       └── SidebarSub
│   │           └── SidebarSubItem
│   └── SidebarFooter
└── Main content
    └── SidebarTrigger`} />

      <DocHeading id="structure">Structure</DocHeading>
      <p>The sidebar contains a header, grouped navigation content and a footer. Put the trigger and main content alongside it.</p>
      <img src="https://ui.shadcn.com/images/sidebar-structure.png" alt="Sidebar structure" className="mt-6 w-full rounded-2xl border dark:hidden" />
      <img src="https://ui.shadcn.com/images/sidebar-structure-dark.png" alt="Sidebar structure" className="mt-6 hidden w-full rounded-2xl border dark:block" />

      <DocHeading id="sidebar-provider">SidebarProvider</DocHeading>
      <p>MyGo uses an application-owned <code>*ui.Signal[bool]</code> for collapsed state rather than a React provider. Share the signal with the sidebar, its items and trigger.</p>
      <p>Call <code>SidebarShortcut(props)</code> once per layout to enable Cmd+B on macOS and Ctrl+B on other platforms.</p>

      <DocHeading id="sidebar">Sidebar</DocHeading>
      <p>The panel fills its parent&apos;s height. Place it on the chosen side in the parent layout; <code>Side</code> controls its border.</p>
      <ApiTable rows={[
        ["Width", "float32", "240"],
        ["Collapsed", "*ui.Signal[bool]", "nil (always expanded)"],
        ["Collapsible", '"icon" | "offcanvas" | "none"', '"icon"'],
        ["Side", '"left" | "right"', '"left"'],
      ]} />
      <p>The floating and inset variants and a mobile drawer are not currently provided by MyGo.</p>

      <DocHeading id="use-sidebar">useSidebar</DocHeading>
      <p>Read or update the shared <code>Collapsed</code> signal directly. The MyGo API does not require a hook.</p>

      <DocHeading id="sidebar-header">SidebarHeader</DocHeading>
      <p>Use <code>SidebarHeader</code> for the workspace switcher or branding at the top.</p>
      <CodeBlock lang="go" code={`components.SidebarHeader(func() {
    ui.Text("Acme Inc")
})`} />

      <DocHeading id="sidebar-footer">SidebarFooter</DocHeading>
      <p>Use <code>SidebarFooter</code> for the account menu or other actions at the bottom.</p>
      <CodeBlock lang="go" code={`components.SidebarFooter(func() {
    ui.Text("shadcn")
})`} />

      <DocHeading id="sidebar-content">SidebarContent</DocHeading>
      <p>Put navigation groups in the scrollable area between the header and footer.</p>
      <CodeBlock lang="go" code={`components.SidebarContent(func() {
    components.SidebarGroup("Application", func() {
        // Navigation items
    }, collapsed)
})`} />

      <DocHeading id="sidebar-group">SidebarGroup</DocHeading>
      <p>A group adds a label and contains related items. Pass the collapsed signal to hide the label in icon mode.</p>
      <CodeBlock lang="go" code={`components.SidebarGroup("Platform", func() {
    components.SidebarItem("Playground", components.SidebarItemProps{Collapsed: collapsed})
}, collapsed)`} />

      <DocHeading id="sidebar-menu">SidebarMenu</DocHeading>
      <p>Build menus with <code>SidebarItem</code> and nested <code>SidebarSub</code> items inside a group.</p>
      <img src="https://ui.shadcn.com/images/sidebar-menu.png" alt="Sidebar menu" className="mt-6 w-full rounded-2xl border dark:hidden" />
      <img src="https://ui.shadcn.com/images/sidebar-menu-dark.png" alt="Sidebar menu" className="mt-6 hidden w-full rounded-2xl border dark:block" />

      <DocHeading id="sidebar-menu-button">SidebarMenuButton</DocHeading>
      <p><code>SidebarItem</code> returns the element; attach <code>OnClick</code> to handle selection. Use <code>Active</code> to mark the current page.</p>
      <ApiTable rows={[
        ["Icon", "*ui.SVG", "nil"],
        ["Active", "bool", "false"],
        ["Collapsed", "*ui.Signal[bool]", "nil"],
        ["Expanded", "*ui.Signal[bool]", "nil"],
      ]} />
      <CodeBlock lang="go" code={`components.SidebarItem("Home", components.SidebarItemProps{
    Active: true, Collapsed: collapsed,
}).OnClick(func() { /* navigate */ })`} />

      <DocHeading id="sidebar-menu-action">SidebarMenuAction</DocHeading>
      <p>Compose a separate button or dropdown alongside an item when a menu action is needed; there is no dedicated MyGo menu-action component.</p>

      <DocHeading id="sidebar-menu-sub">SidebarMenuSub</DocHeading>
      <p>Set an item&apos;s <code>Expanded</code> signal and render its nested entries while open.</p>
      <CodeBlock lang="go" code={`components.SidebarItem("Playground", components.SidebarItemProps{
    Collapsed: collapsed, Expanded: expanded,
})
ui.Show(expanded.Get() && !collapsed.Get(), func() {
    components.SidebarSub(func() {
        components.SidebarSubItem("History", false)
    })
})`} />

      <DocHeading id="sidebar-menu-badge">SidebarMenuBadge</DocHeading>
      <p>Compose a <code>Badge</code> with a menu row to display a count or status.</p>
      <CodeBlock lang="go" code={`components.Badge("24", components.BadgeProps{})`} />

      <DocHeading id="sidebar-menu-skeleton">SidebarMenuSkeleton</DocHeading>
      <p>Use <code>Skeleton</code> elements as placeholders while navigation loads.</p>
      <CodeBlock lang="go" code={`components.Skeleton().Style(s.Width(120), s.Height(16))`} />

      <DocHeading id="sidebar-trigger">SidebarTrigger</DocHeading>
      <p>Place the trigger in the content header and pass it the same <code>SidebarProps</code> as the sidebar.</p>
      <CodeBlock lang="go" code={`components.SidebarTrigger(components.SidebarProps{Collapsed: collapsed})`} />

      <DocHeading id="sidebar-rail">SidebarRail</DocHeading>
      <p>In icon mode, the MyGo sidebar collapses to a 48 DIP rail. Use <code>SidebarTrigger</code> or <code>SidebarFold</code> to toggle it.</p>

      <DocHeading id="controlled-sidebar">Controlled Sidebar</DocHeading>
      <p>The application owns the collapsed signal, so it can also update it directly in response to other controls.</p>
      <CodeBlock lang="go" code={`collapsed.Set(!collapsed.Get())`} />

      <DocHeading id="theming">Theming</DocHeading>
      <p>The sidebar uses the active MyGo theme&apos;s <code>Sidebar</code>, foreground, accent and border colors.</p>

      <DocHeading id="styling">Styling</DocHeading>
      <p>Apply layout and styling methods to returned MyGo elements, or compose custom content in the header, groups and footer.</p>

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use right-to-left layout and place the sidebar on the right. Switch languages to try both directions.</p>
      <Example id="rtl-example" demo="sidebar/rtl" source={rtlSrc} height={560} scroll preview={<SidebarPreview />} />

      <DocHeading id="changelog">Changelog</DocHeading>
      <p>The upstream changelog describes React and CSS migration steps; MyGo uses its own component API and theme.</p>
    </DocsPage>
  )
}
