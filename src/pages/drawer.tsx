import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/drawer/delivery.go?raw"
import examplesSrc from "@catalog/drawer/examples.go?raw"
import nestedSrc from "@catalog/drawer/nested.go?raw"
import responsiveSrc from "@catalog/drawer/responsive.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["custom-sizes", "Custom Sizes"],
  ["styling", "Styling"],
  ["position", "Position"],
  ["swipe-handle", "Swipe Handle"],
  ["nested", "Nested"],
  ["non-modal", "Non Modal"],
  ["snap-points", "Snap Points"],
  ["responsive", "Responsive"],
  ["migrating-from-vaul", "Migrating from the Sheet-based Drawer"],
  ["api-reference", "API Reference"],
]

export function DrawerPage() {
  return (
    <DocsPage
      title="Drawer"
      description="A swipeable panel that opens from the edge of the window."
      toc={toc}
      prev={{ title: "Direction", to: "/docs/components/direction" }}
      next={{ title: "Dropdown Menu", to: "/docs/components/dropdown-menu" }}
    >
      <Example
        id="demo"
        demo="drawer/demo"
        source={demoSrc}
        height={580}
        scroll
        preview={<Button variant="secondary" className="rounded-full">Open Drawer</Button>}
      />
      <p>
        Drawer is now a standalone MyGo component. The earlier Drawer example used a
        bottom Sheet; see the <a href="#migrating-from-vaul">migration guide</a> if you
        want to adopt the new component.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func example() {
    trigger := components.Button("Open", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Radius(999))
    open := ui.NewSignal(false)
    trigger.OnClick(func() {
        open.Set(true)
    })

    const title = "Are you absolutely sure?"
    components.Drawer(open, components.DrawerProps{Title: title}, func() {
        components.DrawerHeader(title, "This action cannot be undone.")
        ui.Column().Style(s.Padding(16)).Children(func() { /* Content here */ })
        components.DrawerFooter(func() {
            components.Button("Submit", components.ButtonProps{}).Style(s.Radius(999)).OnClick(func() {
                open.Set(false)
            })
            components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Radius(999)).OnClick(func() {
                open.Set(false)
            })
        })
    })
}`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a <code>Drawer</code>:</p>
      <CodeBlock
        lang="text"
        code={`Button (opens the drawer)
Drawer
├── DrawerHeader
│   ├── Title
│   └── Description
├── Content (optional scroll region)
└── DrawerFooter`}
      />
      <p>
        The component builds the overlay, panel and swipe region for you. Close actions
        clear the same open signal used by the trigger.
      </p>

      <DocHeading id="custom-sizes">Custom Sizes</DocHeading>
      <p>
        Vertical drawers size to their content and leave up to 96 DIPs of viewport space by
        default. Side drawers use 75% of the viewport width, or 384 DIPs on wider windows.
        Set <code>Height</code> or <code>MaxHeight</code> for a vertical drawer, and
        <code> Width</code> for a side drawer.
      </p>
      <CodeBlock lang="go" code={`height := ui.Current().Size().Get().Height
components.Drawer(open, components.DrawerProps{Height: height * 0.5}, content)
components.Drawer(open, components.DrawerProps{
    SwipeDirection: components.DrawerLeft,
    Width: 384,
}, content)`} />
      <p>Let the scroll region grow and shrink between the fixed header and footer:</p>
      <CodeBlock lang="go" code={`components.DrawerHeader(title, description)
ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(16)).Children(body)
components.DrawerFooter(actions)`} />

      <DocHeading id="styling">Styling</DocHeading>
      <p>
        Drawer uses the current popover, border and muted theme tokens. Set <code>Inset</code>{" "}
        to change the gap from the window edges, or <code>OverlayMinOpacity</code> to
        keep a minimum fraction of the overlay visible as the drawer is dragged.
      </p>
      <p>
        Use <code>SwipeDirection</code> to choose the axis when composing content, and
        the active snap point to change what you render in compact and expanded states.
        There are no CSS data attributes in the MyGo canvas.
      </p>

      <DocHeading id="position">Position</DocHeading>
      <p>
        Set <code>SwipeDirection</code> to <code>DrawerUp</code>, <code>DrawerRight</code>,{" "}
        <code>DrawerDown</code> (the default), or <code>DrawerLeft</code>. It names both
        the edge and the direction you swipe to close.
      </p>
      <Example id="position-example" demo="drawer/sides" source={examplesSrc} height={420}
        preview={<Button variant="secondary" className="rounded-full">Open Left Drawer</Button>} />

      <DocHeading id="swipe-handle">Swipe Handle</DocHeading>
      <p>Set <code>ShowSwipeHandle: true</code> to show a grip at the exposed edge. Drag it to dismiss the drawer.</p>
      <Example id="swipe-handle-example" demo="drawer/swipe-handle" source={examplesSrc} height={560}
        preview={<Button variant="secondary" className="rounded-full">Open Drawer</Button>} />

      <DocHeading id="nested">Nested</DocHeading>
      <p>
        Open a drawer from inside another drawer. Parent drawers stay mounted behind the
        frontmost drawer. Pass each parent the number of open descendants as <code>StackDepth</code>{" "}
        to show the stack.
      </p>
      <Example id="nested-example" demo="drawer/nested" source={nestedSrc} height={520}
        preview={<Button variant="secondary" className="rounded-full">Open Drawer</Button>} />

      <DocHeading id="non-modal">Non Modal</DocHeading>
      <p>
        Set <code>NonModal: true</code> to leave the rest of the window interactive.
        Combine it with <code>DisablePointerDismissal: true</code> to keep the drawer
        open when the user clicks outside it.
      </p>
      <Example id="non-modal-example" demo="drawer/non-modal" source={examplesSrc} height={420}
        preview={<Button variant="outline" className="rounded-full">Non Modal</Button>} />

      <DocHeading id="snap-points">Snap Points</DocHeading>
      <p>
        Use <code>SnapPoints</code> for preset heights on a vertical drawer. Values from
        zero (exclusive) to one are viewport fractions; values greater than one are DIPs.
        Drag the handle or focus it and use the arrow keys to change heights.
        Pass a <code>SnapPoint</code> signal and an optional <code>OnSnapPointChange</code>{" "}
        callback to track the active point.
      </p>
      <Example id="snap-points-example" demo="drawer/snap-points" source={examplesSrc} height={660}
        preview={<Button variant="outline" className="rounded-full">Open Snap Drawer</Button>} />

      <DocHeading id="responsive">Responsive</DocHeading>
      <p>
        Share the same form between <code>Dialog</code> and <code>Drawer</code>.
        The demo uses a dialog in a wide preview and a bottom drawer in a narrow one.
      </p>
      <Example id="responsive-example" demo="drawer/dialog" source={responsiveSrc} height={460}
        preview={<Button variant="outline" className="rounded-full">Edit Profile</Button>} />

      <DocHeading id="migrating-from-vaul">Migrating from the Sheet-based Drawer</DocHeading>
      <p>
        MyGo never used Vaul. To migrate the old demo pattern, swap <code>Sheet</code>{" "}
        for <code>Drawer</code>, use <code>SwipeDirection</code> instead of <code>Side</code>,
        and replace <code>Size</code> with <code>Height</code> or <code>Width</code>.
        Add explicit close actions in <code>DrawerFooter</code> as needed. Existing Sheet
        code continues to work.
      </p>
      <CodeBlock lang="go" code={`components.Drawer(open, components.DrawerProps{
    SwipeDirection: components.DrawerDown,
    Height: 220,
    Title: "Move Goal",
}, content)`} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <ApiTable rows={[
        ["Title", "string", '""'],
        ["SwipeDirection", "DrawerSwipeDirection", "DrawerDown"],
        ["ShowSwipeHandle", "bool", "false"],
        ["NonModal", "bool", "false"],
        ["DisablePointerDismissal", "bool", "false"],
        ["Width, Height, MaxHeight", "float32", "automatic"],
        ["Inset", "float32", "8 DIPs"],
        ["OverlayMinOpacity", "float32", "0; 0.5 with snap points"],
        ["StackDepth", "int", "0"],
        ["SnapPoints", "[]float32", "nil"],
        ["SnapPoint", "*ui.Signal[float32]", "nil"],
        ["OnSnapPointChange", "func(float32)", "nil"],
      ]} />
      <p>See <a href="https://base-ui.com/react/components/drawer">Base UI</a> for the original React API.</p>
    </DocsPage>
  )
}