import * as React from "react"
import { Link, useLocation } from "react-router-dom"
import {
  aiElementTitle,
  aiElements,
  components,
  componentTitle,
} from "@/components/site-sidebar"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

const sections = [
  { label: "Introduction", to: "/docs" },
  { label: "Components", to: "/docs/components" },
  { label: "AI Elements", to: "/docs/ai-elements" },
  { label: "Installation", to: "/docs/installation" },
  { label: "Theming", to: "/docs/theming" },
  { label: "Dark Mode", to: "/docs/dark-mode" },
]

// The mobile menu from ui.shadcn.com: a hamburger to the left of the header
// that opens a full-height, blurred panel with the site nav, the docs
// sections and every component.
export function MobileNav({
  items,
  className,
}: {
  items: { label: string; to: string }[]
  className?: string
}) {
  // Remembers the route the menu was opened on, so navigating closes it
  // without an effect.
  const [openAt, setOpenAt] = React.useState<string | null>(null)
  const { pathname } = useLocation()
  const open = openAt === pathname
  const rootRef = React.useRef<HTMLDivElement>(null)

  // Close when the desktop header takes over.
  React.useEffect(() => {
    const desktop = window.matchMedia("(min-width: 64rem)")
    const onChange = () => {
      if (desktop.matches) setOpenAt(null)
    }
    desktop.addEventListener("change", onChange)
    return () => desktop.removeEventListener("change", onChange)
  }, [])

  React.useEffect(() => {
    if (!open) return
    const previous = document.body.style.overflow
    document.body.style.overflow = "hidden"
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenAt(null)
    }
    const onPointerDown = (event: PointerEvent) => {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpenAt(null)
      }
    }
    document.addEventListener("keydown", onKeyDown)
    document.addEventListener("pointerdown", onPointerDown)
    return () => {
      document.body.style.overflow = previous
      document.removeEventListener("keydown", onKeyDown)
      document.removeEventListener("pointerdown", onPointerDown)
    }
  }, [open])

  return (
    <div ref={rootRef} className={cn("flex lg:hidden", className)}>
      <Button
        type="button"
        variant="ghost"
        className="extend-touch-target h-8 touch-manipulation items-center justify-start gap-2.5 p-0! hover:bg-transparent focus-visible:bg-transparent focus-visible:ring-0 active:bg-transparent aria-expanded:bg-transparent! dark:hover:bg-transparent"
        aria-expanded={open}
        aria-controls="mobile-nav"
        onClick={() => setOpenAt(open ? null : pathname)}
      >
        <div className="relative flex h-8 w-4 items-center justify-center">
          <div className="relative size-4">
            <span
              className={cn(
                "absolute left-0 block h-0.5 w-4 bg-foreground transition-all duration-100",
                open ? "top-[0.4rem] -rotate-45" : "top-1"
              )}
            />
            <span
              className={cn(
                "absolute left-0 block h-0.5 w-4 bg-foreground transition-all duration-100",
                open ? "top-[0.4rem] rotate-45" : "top-2.5"
              )}
            />
          </div>
          <span className="sr-only">Toggle Menu</span>
        </div>
        <span className="flex h-8 items-center text-lg leading-none font-medium">
          Menu
        </span>
      </Button>
      {open && (
        <div
          id="mobile-nav"
          role="dialog"
          aria-label="Menu"
          className="no-scrollbar fixed inset-x-0 top-(--header-height) bottom-0 z-50 overflow-y-auto rounded-none border-none bg-background/90 shadow-none backdrop-blur duration-100"
        >
          <div className="flex flex-col gap-12 px-6 py-6">
            <div className="flex flex-col gap-4">
              <div className="text-sm font-medium text-muted-foreground">Menu</div>
              <div className="flex flex-col gap-3">
                {items.map((item) => (
                  <MobileLink key={item.to} to={item.to} onOpenChange={() => setOpenAt(null)}>
                    {item.label}
                  </MobileLink>
                ))}
              </div>
            </div>
            <div className="flex flex-col gap-4">
              <div className="text-sm font-medium text-muted-foreground">
                Sections
              </div>
              <div className="flex flex-col gap-3">
                {sections.map((item) => (
                  <MobileLink key={item.to} to={item.to} onOpenChange={() => setOpenAt(null)}>
                    {item.label}
                  </MobileLink>
                ))}
              </div>
            </div>
            <div className="flex flex-col gap-4">
              <div className="text-sm font-medium text-muted-foreground">
                Components
              </div>
              <div className="flex flex-col gap-3">
                {components.map((slug) => (
                  <MobileLink
                    key={slug}
                    to={`/docs/components/${slug}`}
                    onOpenChange={() => setOpenAt(null)}
                  >
                    {componentTitle(slug)}
                  </MobileLink>
                ))}
              </div>
            </div>
            <div className="flex flex-col gap-4">
              <div className="text-sm font-medium text-muted-foreground">
                AI Elements
              </div>
              <div className="flex flex-col gap-3">
                <MobileLink to="/docs/ai-elements" onOpenChange={() => setOpenAt(null)}>
                  Introduction
                </MobileLink>
                {aiElements.map((slug) => (
                  <MobileLink
                    key={slug}
                    to={`/docs/ai-elements/${slug}`}
                    onOpenChange={() => setOpenAt(null)}
                  >
                    {aiElementTitle(slug)}
                  </MobileLink>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function MobileLink({
  to,
  onOpenChange,
  children,
}: {
  to: string
  onOpenChange: () => void
  children: React.ReactNode
}) {
  return (
    <Link
      to={to}
      onClick={onOpenChange}
      className="flex items-center gap-2 text-2xl font-medium"
    >
      {children}
    </Link>
  )
}
