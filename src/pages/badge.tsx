import type * as React from "react"
import { ArrowUpRight, BadgeCheck, Bookmark, LoaderCircle } from "lucide-react"
import { ComponentPage } from "@/components/component-page"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/badge/demos.go?raw"

type BVariant = "default" | "secondary" | "destructive" | "outline" | "ghost" | "link"

const variantClass: Record<BVariant, string> = {
  default: "bg-primary text-primary-foreground",
  secondary: "bg-secondary text-secondary-foreground",
  destructive: "bg-destructive/10 text-destructive dark:bg-destructive/20",
  outline: "border-border text-foreground",
  ghost: "hover:bg-muted hover:text-muted-foreground dark:hover:bg-muted/50",
  link: "text-primary underline-offset-4 hover:underline",
}

function B({
  variant = "default",
  className,
  children,
  href,
}: {
  variant?: BVariant
  className?: string
  children: React.ReactNode
  href?: string
}) {
  const cls = cn(
    "inline-flex h-5 shrink-0 items-center justify-center gap-1 overflow-hidden whitespace-nowrap rounded-full border border-transparent px-2 text-xs font-medium transition-all [&>svg]:size-3",
    variantClass[variant],
    className
  )
  if (href) {
    return (
      <a href={href} className={cls}>
        {children}
      </a>
    )
  }
  return <span className={cls}>{children}</span>
}

const colorPairs = [
  ["Blue", "bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300"],
  ["Green", "bg-green-50 text-green-700 dark:bg-green-950 dark:text-green-300"],
  ["Sky", "bg-sky-50 text-sky-700 dark:bg-sky-950 dark:text-sky-300"],
  ["Purple", "bg-purple-50 text-purple-700 dark:bg-purple-950 dark:text-purple-300"],
  ["Red", "bg-red-50 text-red-700 dark:bg-red-950 dark:text-red-300"],
] as const

export function BadgePage() {
  return (
    <ComponentPage
      title="Badge"
      description="Displays a badge or a component that looks like a badge."
      hero={{
        id: "demo",
        demo: "badge/demo",
        source: demoSrc,
        preview: (
          <div className="flex w-full flex-wrap justify-center gap-2">
            <B>Badge</B>
            <B variant="secondary">Secondary</B>
            <B variant="destructive">Destructive</B>
            <B variant="outline">Outline</B>
          </div>
        ),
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
          preview: (
            <div className="flex flex-wrap gap-2">
              <B>Default</B>
              <B variant="secondary">Secondary</B>
              <B variant="destructive">Destructive</B>
              <B variant="outline">Outline</B>
              <B variant="ghost">Ghost</B>
            </div>
          ),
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
          preview: (
            <div className="flex flex-wrap gap-2">
              <B variant="secondary" className="pl-1.5">
                <BadgeCheck />
                Verified
              </B>
              <B variant="outline" className="pr-1.5">
                Bookmark
                <Bookmark />
              </B>
            </div>
          ),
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
          preview: (
            <div className="flex flex-wrap gap-2">
              <B variant="destructive" className="pl-1.5">
                <LoaderCircle className="animate-spin" />
                Deleting
              </B>
              <B variant="secondary" className="pr-1.5">
                Generating
                <LoaderCircle className="animate-spin" />
              </B>
            </div>
          ),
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
          preview: (
            <B href="#link" className="pr-1.5">
              Open Link
              <ArrowUpRight />
            </B>
          ),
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
          preview: (
            <div className="flex flex-wrap gap-2">
              {colorPairs.map(([label, cls]) => (
                <B key={label} className={cls}>
                  {label}
                </B>
              ))}
            </div>
          ),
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
          preview: (
            <div dir="rtl" className="flex w-full flex-wrap justify-center gap-2">
              <B>شارة</B>
              <B variant="secondary">ثانوي</B>
              <B variant="destructive">مدمر</B>
              <B variant="outline">مخطط</B>
              <B variant="secondary" className="pl-1.5">
                <BadgeCheck />
                متحقق
              </B>
              <B variant="outline" className="pr-1.5">
                إشارة مرجعية
                <Bookmark />
              </B>
            </div>
          ),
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