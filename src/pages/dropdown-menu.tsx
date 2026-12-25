import { ChevronDown, CircleAlert } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import portrait from "@catalog/avatar/avatars/shadcn.jpg"
import demoSrc from "@catalog/dropdownmenu/demos.go?raw"
import choicesSrc from "@catalog/dropdownmenu/choices.go?raw"
import advancedSrc from "@catalog/dropdownmenu/advanced.go?raw"
import rtlSrc from "@catalog/dropdownmenu/rtl.go?raw"

const examples = [
  { id: "basic", title: "Basic", description: "A basic dropdown menu with labels and separators.", source: demoSrc },
  { id: "submenu", title: "Submenu", description: <>Use <code>DropdownMenuSubMenu</code> to nest secondary actions.</>, source: demoSrc },
  { id: "shortcuts", title: "Shortcuts", description: <>Set <code>Shortcut</code> on an item to show a keyboard hint. Bind the shortcut separately in your app.</>, source: demoSrc, height: 340 },
  { id: "icons", title: "Icons", description: "Combine icons with labels for quick scanning.", source: demoSrc },
  { id: "checkboxes", title: "Checkboxes", description: <>Use <code>DropdownMenuCheckItem</code> for toggles, or <code>DropdownMenuCheckItemWith</code> for options such as a disabled row.</>, source: choicesSrc },
  { id: "checkboxes-icons", title: "Checkboxes Icons", description: "Add icons to checkbox items.", source: choicesSrc, trigger: "Notifications" },
  { id: "radio-group", title: "Radio Group", description: <>Use <code>DropdownMenuRadioItem</code> with a shared selected value for exclusive choices.</>, source: choicesSrc },
  { id: "radio-icons", title: "Radio Icons", description: "Show radio options with icons.", source: choicesSrc, trigger: "Payment Method" },
  { id: "destructive", title: "Destructive", description: <>Set <code>Destructive: true</code> for irreversible actions.</>, source: demoSrc, trigger: "Actions" },
  { id: "avatar", title: "Avatar", description: "An account menu triggered by an avatar.", source: advancedSrc,
    preview: <Button variant="ghost" size="icon" className="rounded-full" aria-label="Open account menu"><img src={portrait} alt="" className="size-8 rounded-full object-cover" /></Button> },
  { id: "complex", title: "Complex", description: "A richer example combining groups, icons, and submenus.", source: advancedSrc, trigger: "Complex Menu", height: 500 },
  { id: "rtl", title: "RTL", description: <>Wrap the trigger and menu in <code>DirectionProvider</code> to enable right-to-left layout. Use the language selector to compare Arabic, Hebrew, and English.</>,
    source: rtlSrc, height: 580, preview: <RtlPreview /> },
]

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ...examples.map(({ id, title }): TocItem => [id, title]),
  ["api-reference", "API Reference"],
]

function RtlPreview() {
  return (
    <div className="absolute inset-0 flex flex-col text-sm">
      <div dir="ltr" className="flex h-16 shrink-0 items-center border-b px-4">
        <div className="flex h-7 w-36 items-center justify-between rounded-lg border bg-background px-2.5">
          Arabic (العربية) <ChevronDown className="size-4 text-muted-foreground" />
        </div>
        <button
          type="button"
          aria-label="Toggle"
          className="ml-auto flex size-7 items-center justify-center rounded-lg text-foreground hover:bg-muted"
        >
          <CircleAlert className="size-4" />
        </button>
      </div>
      <div className="flex flex-1 items-start justify-center pt-3">
        <Button dir="rtl" variant="outline">
          افتح القائمة
        </Button>
      </div>
    </div>
  )
}

export function DropdownMenuPage() {
  return (
    <DocsPage
      title="Dropdown Menu"
      description="Displays a menu to the user — such as a set of actions or functions — triggered by a button."
      toc={toc}
      prev={{ title: "Drawer", to: "/docs/components/drawer" }}
      next={{ title: "Empty", to: "/docs/components/empty" }}
    >
      <Example id="demo" demo="dropdown-menu/demo" source={demoSrc} height={420} scroll
        preview={<Button variant="outline">Open</Button>} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func example() {
    trigger := components.Button("Open", components.ButtonProps{Variant: components.ButtonOutline})
    open := ui.NewSignal(false)
    components.DropdownMenu(trigger, open, components.DropdownMenuProps{}, func() {
        item := func(label string) {
            components.DropdownMenuItem(label, components.DropdownMenuItemProps{}).OnClick(func() {
                open.Set(false)
            })
        }
        components.DropdownMenuLabel("My Account")
        item("Profile")
        item("Billing")
        components.DropdownMenuSeparator()
        item("Team")
        item("Subscription")
    })
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a <code>DropdownMenu</code>:</p>
      <CodeBlock lang="text" code={`Button (menu trigger)
DropdownMenu
├── DropdownMenuLabel
├── DropdownMenuItem
├── DropdownMenuSeparator
├── DropdownMenuCheckItem
├── DropdownMenuRadioItem (shared selected value)
└── DropdownMenuSubMenu
    ├── DropdownMenuLabel
    └── DropdownMenuItem`} />

      {examples.map(({ id, title, description, source, trigger, height, preview }) => (
        <section key={id}>
          <DocHeading id={id}>{title}</DocHeading>
          <p>{description}</p>
          <Example
            id={`${id}-example`}
            demo={`dropdown-menu/${id}`}
            source={source}
            height={height ?? (id === "submenu" ? 340 : 288)}
            scroll={id === "basic" || id === "complex" || id === "rtl"}
            preview={preview ?? <Button variant="outline">{trigger ?? "Open"}</Button>}
          />
        </section>
      ))}

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p><code>DropdownMenuProps</code> control the popup:</p>
      <ApiTable rows={[
        ["Width", "float32", "fit content (minimum 128)"],
        ["AlignEnd", "bool", "false"],
      ]} />
      <p><code>DropdownMenuItemProps</code> style actions, toggles, and radio choices:</p>
      <ApiTable rows={[
        ["Icon", "*ui.SVG", "nil"],
        ["Shortcut", "string", '""'],
        ["Destructive", "bool", "false"],
        ["Disabled", "bool", "false"],
      ]} />
      <p>
        <code>DropdownMenuSubMenuWith</code> accepts a leading <code>Icon</code> and optional{" "}
        <code>ChildOpen</code> signal to keep a parent submenu open while its descendant is in use.
        For the original React API, see <a href="https://base-ui.com/react/components/menu#api-reference">Base UI</a>.
      </p>
    </DocsPage>
  )
}