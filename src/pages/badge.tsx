import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/badge/demos.go?raw"

export function BadgePage() {
  return (
    <ComponentPage
      title="Badge"
      description="Displays a badge or a component that looks like a badge."
      hero={{
        id: "demo",
        demo: "badge/demo",
        source: demoSrc,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Badge("Badge", components.BadgeProps{})
// Variant: BadgeDefault | BadgeSecondary | BadgeDestructive | BadgeOutline | BadgeGhost | BadgeLink`}
      sections={[
        {
          id: "variants",
          title: "Variants",
          description: (
            <>
              Use the <code>Variant</code> prop to change the variant of the badge.
            </>
          ),
          demo: "badge/variants",
          source: demoSrc,
        },
        {
          id: "with-icon",
          title: "With Icon",
          description: (
            <>
              You can render an icon inside the badge via <code>Icon</code>. It sits on the left by
              default (as <code>data-icon=&quot;inline-start&quot;</code>); set <code>IconEnd: true</code>{" "}
              to render it on the right.
            </>
          ),
          demo: "badge/icon",
          source: demoSrc,
        },
        {
          id: "with-spinner",
          title: "With Spinner",
          description: (
            <>
              You can render a spinner inside the badge via <code>Spinner</code>; set{" "}
              <code>SpinnerEnd: true</code> to place it on the right.
            </>
          ),
          demo: "badge/spinner",
          source: demoSrc,
        },
        {
          id: "link",
          title: "Link",
          description: (
            <>
              Set <code>Href</code> to render the badge as a link, as the <code>render</code> prop does.
            </>
          ),
          demo: "badge/link",
          source: demoSrc,
        },
        {
          id: "custom-colors",
          title: "Custom Colors",
          description: (
            <>
              You can customize the colors of a badge with <code>Color</code> and <code>TextColor</code>,
              as custom classes such as <code>bg-green-50 dark:bg-green-800</code> do.
            </>
          ),
          demo: "badge/colors",
          source: demoSrc,
        },
        {
          id: "rtl",
          title: "RTL",
          description: (
            <>
              To enable RTL support, see the <a href="/docs/components/direction">direction guide</a>.
            </>
          ),
          demo: "badge/rtl",
          source: demoSrc,
        },
      ]}
      api={[
        {
          name: "Badge",
          rows: [
            ["Variant", "Default | Secondary | Destructive | Outline | Ghost | Link", "Default"],
            ["Icon", "*ui.SVG", "nil"],
            ["IconEnd", "bool", "false"],
            ["Spinner", "bool", "false"],
            ["SpinnerEnd", "bool", "false"],
            ["Color", "s.Color", "variant surface"],
            ["TextColor", "s.Color", "variant text"],
            ["Href", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Avatar", to: "/docs/components/avatar" }}
      next={{ title: "Breadcrumb", to: "/docs/components/breadcrumb" }}
    />
  )
}