import { Link, useLocation } from "react-router-dom"
import { useTheme } from "@/components/theme-provider"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

const nav = [
  { label: "Home", to: "/", match: (p: string) => p === "/" },
  { label: "Docs", to: "/docs/installation", match: (p: string) => p.startsWith("/docs/") && !p.startsWith("/docs/components") },
  { label: "Components", to: "/docs/components", match: (p: string) => p.startsWith("/docs/components") },
]

export function SiteHeader() {
  const { theme, setTheme } = useTheme()
  const { pathname } = useLocation()
  return (
    <header className="sticky top-0 z-50 w-full bg-background">
      <div className="container-wrapper px-6">
        <div className="flex h-(--header-height) items-center **:data-[slot=separator]:h-4!">
          <nav className="hidden items-center gap-0 lg:flex">
            {nav.map((item) => (
              <Button key={item.label} variant="ghost" size="sm" className="px-2.5" asChild>
                <Link to={item.to} data-active={item.match(pathname)} className="relative items-center">
                  {item.label}
                </Link>
              </Button>
            ))}
          </nav>
          <Link to="/" className="font-semibold lg:hidden">
            shadcn-mygo
          </Link>
          <div className="ml-auto flex items-center gap-2 md:flex-1 md:justify-end">
            <div className="hidden w-full flex-1 md:flex md:w-auto md:flex-none">
              <Button
                variant="outline"
                className="relative h-8 w-full justify-start rounded-lg border-none bg-muted pl-3 text-foreground shadow-none transition-colors hover:bg-muted/50 md:w-48 lg:w-40 xl:w-64 dark:bg-card"
              >
                <span className="hidden xl:inline-flex">Search documentation...</span>
                <span className="inline-flex xl:hidden">Search...</span>
                <kbd className="pointer-events-none absolute right-2 hidden h-5 items-center justify-center gap-1 rounded border bg-background px-1 font-sans text-[0.7rem] font-medium text-muted-foreground select-none xl:flex">
                  ⌘K
                </kbd>
              </Button>
            </div>
            <Separator className="ml-2 hidden lg:block" />
            <Button variant="ghost" size="sm" className="h-8 shadow-none" asChild>
              <a
                href="https://github.com/mingslife/shadcn-mygo"
                target="_blank"
                rel="noreferrer"
              >
                <GitHubIcon />
                <span className="w-fit text-xs text-muted-foreground tabular-nums">GitHub</span>
              </a>
            </Button>
            <Separator />
            <Button
              variant="ghost"
              size="icon"
              className="group/toggle extend-touch-target size-8"
              aria-label="Toggle theme"
              onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="24"
                height="24"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="size-4.5"
              >
                <path stroke="none" d="M0 0h24v24H0z" fill="none" />
                <path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" />
                <path d="M12 3l0 18" />
                <path d="M12 9l4.65 -4.65" />
                <path d="M12 14.3l7.37 -7.37" />
                <path d="M12 19.6l8.85 -8.85" />
              </svg>
            </Button>
          </div>
        </div>
      </div>
    </header>
  )
}

function Separator({ className }: { className?: string }) {
  return (
    <div
      data-slot="separator"
      role="separator"
      className={cn("h-4 w-px shrink-0 bg-border", className)}
    />
  )
}

function GitHubIcon() {
  return (
    <svg viewBox="0 0 24 24" className="size-4" fill="currentColor" aria-hidden>
      <path d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.55 0-.27-.01-1.17-.02-2.12-3.2.7-3.88-1.36-3.88-1.36-.52-1.33-1.28-1.68-1.28-1.68-1.04-.71.08-.7.08-.7 1.15.08 1.76 1.18 1.76 1.18 1.03 1.76 2.69 1.25 3.35.96.1-.75.4-1.25.72-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.26.45-2.28 1.18-3.09-.12-.29-.51-1.46.11-3.05 0 0 .96-.31 3.15 1.18a10.9 10.9 0 0 1 2.87-.39c.97 0 1.95.13 2.87.39 2.19-1.49 3.15-1.18 3.15-1.18.62 1.59.23 2.76.11 3.05.73.81 1.18 1.83 1.18 3.09 0 4.41-2.69 5.38-5.26 5.66.41.36.78 1.05.78 2.13 0 1.54-.01 2.78-.01 3.16 0 .3.2.67.8.55A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z" />
    </svg>
  )
}
