import * as React from "react"
import { Link } from "react-router-dom"
import { cn } from "@/lib/utils"

// LinkedCard: the ui.shadcn.com LinkedCard used for setup options and card
// grids; local paths route through react-router, "#" anchors and external
// URLs are plain links.
export function LinkedCard({
  href,
  className,
  children,
}: {
  href: string
  className?: string
  children: React.ReactNode
}) {
  const base = cn(
    "flex w-full flex-col items-center rounded-2xl bg-surface p-6 text-surface-foreground transition-colors hover:bg-surface/80 sm:p-10",
    className
  )
  if (href.startsWith("/")) {
    return (
      <Link data-not-typeset to={href} className={base}>
        {children}
      </Link>
    )
  }
  return (
    <a data-not-typeset href={href} className={base}>
      {children}
    </a>
  )
}
