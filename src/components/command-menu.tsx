import * as React from "react"
import { useNavigate } from "react-router-dom"
import { ArrowRight, CornerDownLeft, Search } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  aiElementTitle,
  aiElements,
  components,
  componentTitle,
} from "@/components/site-sidebar"
import { cn } from "@/lib/utils"

type SearchItem = {
  title: string
  url: string
  group: "Pages" | "Components" | "AI Elements"
  keywords: string[]
  isComponent: boolean
}

const pageItems: SearchItem[] = [
  { title: "Home", url: "/", keywords: ["home", "landing", "index"] },
  { title: "Introduction", url: "/docs", keywords: ["docs", "getting started"] },
  {
    title: "Installation",
    url: "/docs/installation",
    keywords: ["install", "setup", "getting started", "go get"],
  },
  { title: "Theming", url: "/docs/theming", keywords: ["theme", "colors", "css variables", "tokens"] },
  { title: "Dark Mode", url: "/docs/dark-mode", keywords: ["dark", "theme", "toggle"] },
  { title: "Components", url: "/docs/components", keywords: ["all components", "overview", "list"] },
  { title: "AI Elements", url: "/docs/ai-elements", keywords: ["ai", "ai elements", "agent", "patterns"] },
].map((item) => ({ ...item, group: "Pages" as const, isComponent: false }))

const componentItems: SearchItem[] = components.map((slug) => ({
  title: componentTitle(slug),
  url: `/docs/components/${slug}`,
  group: "Components",
  keywords: [slug, "component"],
  isComponent: true,
}))

const aiElementItems: SearchItem[] = aiElements.map((slug) => ({
  title: aiElementTitle(slug),
  url: `/docs/ai-elements/${slug}`,
  group: "AI Elements",
  keywords: [slug, "ai element", "pattern"],
  isComponent: true,
}))

const allItems = [...pageItems, ...componentItems, ...aiElementItems]

function matches(item: SearchItem, query: string) {
  const tokens = query.toLowerCase().split(/\s+/).filter(Boolean)
  if (tokens.length === 0) return true
  const haystack = `${item.title} ${item.keywords.join(" ")}`.toLowerCase()
  return tokens.every((token) => haystack.includes(token))
}

// The shadcn/ui command menu: a searchable dialog with grouped pages and
// components, opened from the header button, ⌘K / Ctrl+K or "/".
export function CommandMenu() {
  const navigate = useNavigate()
  const [open, setOpen] = React.useState(false)
  const [query, setQuery] = React.useState("")
  const [selectedIndex, setSelectedIndex] = React.useState(0)
  const inputRef = React.useRef<HTMLInputElement>(null)
  const listRef = React.useRef<HTMLDivElement>(null)

  const results = React.useMemo(
    () => allItems.filter((item) => matches(item, query)),
    [query]
  )

  const groups = React.useMemo(() => {
    const pages = results.filter((item) => item.group === "Pages")
    const componentResults = results.filter((item) => item.group === "Components")
    const aiElementResults = results.filter((item) => item.group === "AI Elements")
    const offset = pages.length + componentResults.length
    return [
      {
        heading: "Pages",
        items: pages.map((item, i) => ({ item, index: i })),
      },
      {
        heading: "Components",
        items: componentResults.map((item, i) => ({
          item,
          index: pages.length + i,
        })),
      },
      {
        heading: "AI Elements",
        items: aiElementResults.map((item, i) => ({
          item,
          index: offset + i,
        })),
      },
    ].filter((group) => group.items.length > 0)
  }, [results])

  const openDialog = React.useCallback(() => {
    setQuery("")
    setSelectedIndex(0)
    setOpen(true)
  }, [])

  const select = React.useCallback(
    (item: SearchItem) => {
      setOpen(false)
      navigate(item.url)
    },
    [navigate]
  )

  React.useEffect(() => {
    const down = (e: KeyboardEvent) => {
      if ((e.key === "k" && (e.metaKey || e.ctrlKey)) || e.key === "/") {
        if (
          (e.target instanceof HTMLElement && e.target.isContentEditable) ||
          e.target instanceof HTMLInputElement ||
          e.target instanceof HTMLTextAreaElement ||
          e.target instanceof HTMLSelectElement
        ) {
          return
        }
        e.preventDefault()
        if (open) {
          setOpen(false)
        } else {
          openDialog()
        }
      }
    }
    document.addEventListener("keydown", down)
    return () => document.removeEventListener("keydown", down)
  }, [open, openDialog])

  React.useEffect(() => {
    if (!open) return
    const frame = requestAnimationFrame(() => inputRef.current?.focus())
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = "hidden"
    return () => {
      cancelAnimationFrame(frame)
      document.body.style.overflow = previousOverflow
    }
  }, [open])

  React.useEffect(() => {
    if (!open) return
    const selected = listRef.current?.querySelector<HTMLElement>(
      `[data-index="${selectedIndex}"]`
    )
    selected?.scrollIntoView({ block: "nearest" })
  }, [open, selectedIndex, query])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (results.length === 0) {
      if (e.key === "Escape") {
        e.preventDefault()
        setOpen(false)
      }
      return
    }
    if (e.key === "ArrowDown") {
      e.preventDefault()
      setSelectedIndex((i) => (i + 1) % results.length)
    } else if (e.key === "ArrowUp") {
      e.preventDefault()
      setSelectedIndex((i) => (i - 1 + results.length) % results.length)
    } else if (e.key === "Home") {
      e.preventDefault()
      setSelectedIndex(0)
    } else if (e.key === "End") {
      e.preventDefault()
      setSelectedIndex(results.length - 1)
    } else if (e.key === "Enter") {
      e.preventDefault()
      const item = results[selectedIndex]
      if (item) select(item)
    } else if (e.key === "Escape") {
      e.preventDefault()
      setOpen(false)
    }
  }

  return (
    <>
      <Button
        type="button"
        variant="outline"
        aria-label="Search documentation"
        onClick={openDialog}
        className="relative h-8 w-full justify-start rounded-lg border-none bg-muted pl-3 text-foreground shadow-none transition-colors hover:bg-muted/50 md:w-48 lg:w-40 xl:w-64 dark:bg-card"
      >
        <span className="hidden xl:inline-flex">Search documentation...</span>
        <span className="inline-flex xl:hidden">Search...</span>
        <kbd className="pointer-events-none absolute right-2 hidden h-5 items-center justify-center gap-1 rounded border bg-background px-1 font-sans text-[0.7rem] font-medium text-muted-foreground select-none xl:flex">
          ⌘K
        </kbd>
      </Button>
      {open && (
        <div
          data-slot="command-overlay"
          className="fixed inset-0 z-50"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) setOpen(false)
          }}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-label="Search documentation..."
            data-slot="command-dialog"
            onKeyDown={handleKeyDown}
            className="fixed top-[15%] left-1/2 z-50 flex w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 flex-col rounded-xl bg-popover p-2 pb-11 text-popover-foreground shadow-2xl ring-4 ring-border/80 outline-none dark:ring-border"
          >
            <div
              data-slot="command-input-wrapper"
              className="flex h-9 items-center gap-2 rounded-md border border-input bg-input/50 px-3"
            >
              <Search className="size-4 shrink-0 text-muted-foreground" />
              <input
                ref={inputRef}
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value)
                  setSelectedIndex(0)
                }}
                placeholder="Search documentation..."
                role="combobox"
                aria-expanded="true"
                aria-controls="command-menu-list"
                aria-autocomplete="list"
                aria-activedescendant={
                  results[selectedIndex] ? `command-item-${selectedIndex}` : undefined
                }
                className="h-9 w-full bg-transparent text-sm outline-none placeholder:text-muted-foreground"
              />
            </div>
            <div
              ref={listRef}
              id="command-menu-list"
              role="listbox"
              aria-label="Search results"
              className="no-scrollbar max-h-[300px] min-h-80 scroll-py-1 scroll-pt-2 scroll-pb-1.5 overflow-x-hidden overflow-y-auto"
            >
              {results.length === 0 ? (
                <div className="py-12 text-center text-sm text-muted-foreground">
                  No results found.
                </div>
              ) : (
                groups.map((group) => (
                  <div
                    key={group.heading}
                    role="group"
                    aria-label={group.heading}
                    className="overflow-hidden p-0 text-foreground"
                  >
                    <div className="p-3 pb-1 text-xs font-medium text-muted-foreground">
                      {group.heading}
                    </div>
                    {group.items.map(({ item, index }) => {
                      const selected = index === selectedIndex
                      return (
                        <div
                          key={item.url}
                          id={`command-item-${index}`}
                          data-index={index}
                          data-selected={selected ? "true" : "false"}
                          role="option"
                          aria-selected={selected}
                          onMouseMove={() => setSelectedIndex(index)}
                          onClick={() => select(item)}
                          className={cn(
                            "relative flex h-9 cursor-default items-center gap-2 rounded-md border border-transparent px-3 text-sm font-medium outline-hidden select-none",
                            "[&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 [&_svg:not([class*='text-'])]:text-muted-foreground",
                            "data-[selected=true]:border-input data-[selected=true]:bg-input/50"
                          )}
                        >
                          {item.isComponent ? (
                            <div className="aspect-square size-4 rounded-full border border-dashed border-muted-foreground" />
                          ) : (
                            <ArrowRight />
                          )}
                          <span className="truncate">{item.title}</span>
                        </div>
                      )
                    })}
                  </div>
                ))
              )}
            </div>
            <div className="absolute inset-x-0 bottom-0 z-20 flex h-10 items-center gap-2 rounded-b-xl border-t border-border bg-muted/50 px-4 text-xs font-medium text-muted-foreground">
              <div className="flex items-center gap-2">
                <DialogKbd>
                  <CornerDownLeft className="size-3" />
                </DialogKbd>
                Go to Page
              </div>
              <div className="ml-auto flex items-center gap-1.5">
                <DialogKbd>↑</DialogKbd>
                <DialogKbd>↓</DialogKbd>
                <span>Navigate</span>
                <DialogKbd className="ml-1">Esc</DialogKbd>
                <span>Close</span>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  )
}

function DialogKbd({ className, ...props }: React.ComponentProps<"kbd">) {
  return (
    <kbd
      className={cn(
        "pointer-events-none flex h-5 items-center justify-center gap-1 rounded border bg-background px-1 font-sans text-[0.7rem] font-medium text-muted-foreground select-none [&_svg:not([class*='size-'])]:size-3",
        className
      )}
      {...props}
    />
  )
}
