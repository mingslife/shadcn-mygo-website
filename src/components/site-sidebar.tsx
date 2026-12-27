import * as React from "react"
import { Link, useLocation } from "react-router-dom"
import { cn } from "@/lib/utils"

// The shadcn/ui component list, in the same order as ui.shadcn.com.
export const components = [
  "accordion", "alert", "alert-dialog", "aspect-ratio", "attachment", "avatar",
  "badge", "breadcrumb", "bubble", "button", "button-group", "calendar", "card",
  "carousel", "chart", "checkbox", "code-block", "collapsible", "combobox",
  "command", "context-menu", "data-table", "date-picker", "dialog", "direction",
  "drawer", "dropdown-menu", "empty", "field", "hover-card", "input",
  "input-group", "input-otp", "item", "kbd", "label", "marker", "menubar",
  "message", "message-scroller", "navigation-menu", "pagination",
  "popover", "progress", "questionnaire", "radio-group", "resizable",
  "scroll-area", "select", "separator", "sheet", "sidebar", "skeleton", "slider",
  "spinner", "switch", "table", "tabs", "textarea", "toast", "toggle",
  "toggle-group", "tooltip", "trace", "typography",
]

// The shadcn/ui AI Elements patterns, in the same order as ui.shadcn.com.
export const aiElements = [
  "chain-of-thought", "chat", "checkpoint", "confirmation", "context",
  "file-tree", "inline-citation", "message", "model-selector", "plan",
  "prompt-input", "queue", "reasoning", "sources", "stack-trace",
  "subagent", "suggestion", "task", "terminal", "test-results", "tool",
]

export function componentTitle(slug: string) {
  if (slug === "input-otp") return "Input OTP"
  return slug
    .split("-")
    .map((w) => w[0].toUpperCase() + w.slice(1))
    .join(" ")
}

export function aiElementTitle(slug: string) {
  if (slug === "chain-of-thought") return "Chain of Thought"
  return componentTitle(slug)
}

const sections = [
  { title: "Introduction", to: "/docs", end: true },
  { title: "Components", to: "/docs/components", prefix: "/docs/components" },
  { title: "AI Elements", to: "/docs/ai-elements", prefix: "/docs/ai-elements" },
  { title: "Installation", to: "/docs/installation" },
  { title: "Theming", to: "/docs/theming" },
  { title: "Dark Mode", to: "/docs/dark-mode" },
]

const SCROLL_KEY = "docs-sidebar-scroll"

export function SiteSidebar() {
  const { pathname } = useLocation()
  const contentRef = React.useRef<HTMLDivElement>(null)

  // Restore the remembered scroll position, or bring the active item into view.
  React.useLayoutEffect(() => {
    const container = contentRef.current
    if (!container) return
    let saved: { pathname: string; scrollTop: number } | null = null
    try {
      saved = JSON.parse(sessionStorage.getItem(SCROLL_KEY) ?? "")
    } catch {}
    if (saved?.pathname === pathname) {
      container.scrollTop = saved.scrollTop
    } else {
      const active = container.querySelector<HTMLElement>('[data-active="true"]')
      if (active) {
        const c = container.getBoundingClientRect()
        const a = active.getBoundingClientRect()
        if (a.top < c.top || a.bottom > c.bottom) {
          container.scrollTop += a.top - c.top - (container.clientHeight - a.height) / 2
        }
      }
    }
    save(container)
  }, [pathname])

  React.useEffect(() => {
    const container = contentRef.current
    if (!container) return
    const onScroll = () => save(container)
    container.addEventListener("scroll", onScroll, { passive: true })
    return () => container.removeEventListener("scroll", onScroll)
  }, [])

  return (
    <aside
      data-slot="sidebar"
      className="sticky top-[calc(var(--header-height)+0.6rem)] z-30 hidden h-[calc(100svh-10rem)] overflow-hidden overscroll-none bg-transparent [--sidebar-menu-width:--spacing(56)] lg:flex lg:w-(--sidebar-width) lg:flex-col"
    >
      {/* Gradient rule instead of a plain border, as on ui.shadcn.com. */}
      <div className="absolute top-12 right-2 bottom-0 hidden h-full w-px bg-[linear-gradient(to_bottom,transparent_0%,var(--border)_10%,var(--border)_90%,transparent_100%)] lg:flex" />
      <div
        ref={contentRef}
        className="scroll-fade flex min-h-0 w-(--sidebar-menu-width) flex-1 flex-col gap-2 overflow-x-hidden overflow-y-auto pl-2.5 scrollbar-none"
      >
        <SidebarGroup label="Sections" className="pt-12">
          {sections.map((item) => (
            <SidebarLink
              key={item.title}
              to={item.to}
              active={
                item.end
                  ? pathname === item.to
                  : item.prefix
                    ? pathname.startsWith(item.prefix)
                    : pathname === item.to
              }
            >
              {item.title}
            </SidebarLink>
          ))}
        </SidebarGroup>
        <SidebarGroup label="Components">
          {components.map((slug) => (
            <SidebarLink
              key={slug}
              to={`/docs/components/${slug}`}
              active={pathname === `/docs/components/${slug}`}
            >
              {componentTitle(slug)}
            </SidebarLink>
          ))}
        </SidebarGroup>
        <SidebarGroup label="AI Elements">
          <SidebarLink to="/docs/ai-elements" active={pathname === "/docs/ai-elements"}>
            Introduction
          </SidebarLink>
          {aiElements.map((slug) => (
            <SidebarLink
              key={slug}
              to={`/docs/ai-elements/${slug}`}
              active={pathname === `/docs/ai-elements/${slug}`}
            >
              {aiElementTitle(slug)}
            </SidebarLink>
          ))}
        </SidebarGroup>
      </div>
    </aside>
  )
}

function save(container: HTMLElement) {
  try {
    sessionStorage.setItem(
      SCROLL_KEY,
      JSON.stringify({ pathname: location.pathname, scrollTop: container.scrollTop })
    )
  } catch {}
}

function SidebarGroup({
  label,
  className,
  children,
}: {
  label: string
  className?: string
  children: React.ReactNode
}) {
  return (
    <div className={cn("relative flex w-full min-w-0 flex-col p-2", className)}>
      <div className="flex h-8 shrink-0 items-center rounded-md px-2 text-xs font-medium text-muted-foreground">
        {label}
      </div>
      <ul className="flex w-full min-w-0 flex-col gap-0.5 text-sm">{children}</ul>
    </div>
  )
}

function SidebarLink({
  to,
  active,
  children,
}: {
  to: string
  active: boolean
  children: React.ReactNode
}) {
  return (
    <li className="group/menu-item relative">
      <Link
        to={to}
        data-active={active}
        className={cn(
          "relative flex h-[30px] w-fit items-center gap-2 overflow-visible rounded-md border border-transparent p-2 text-left text-[0.8rem] font-medium text-sidebar-foreground outline-hidden",
          "after:absolute after:inset-x-0 after:-inset-y-1 after:z-0 after:rounded-md",
          "hover:bg-sidebar-accent hover:text-sidebar-accent-foreground",
          "data-[active=true]:border-accent data-[active=true]:bg-accent data-[active=true]:font-medium data-[active=true]:text-accent-foreground"
        )}
      >
        <span className="absolute inset-0 flex w-(--sidebar-menu-width) bg-transparent" />
        <span className="relative">{children}</span>
      </Link>
    </li>
  )
}
