import * as React from "react"
import { cn } from "@/lib/utils"

// Collapsible code block as on ui.shadcn.com: closed it shows 256px of code
// under an Expand gradient; open it shows the full block with a Collapse
// button at the top right.
export function CodeCollapsible({
  children,
  className,
}: {
  children: React.ReactNode
  className?: string
}) {
  const [open, setOpen] = React.useState(false)
  return (
    <div
      data-state={open ? "open" : "closed"}
      data-slot="collapsible"
      className={cn("group/collapsible relative md:-mx-1", className)}
    >
      <div className="absolute top-1.5 right-9 z-10 flex items-center">
        <button
          type="button"
          aria-expanded={open}
          onClick={() => setOpen((v) => !v)}
          className="h-7 rounded-md px-2 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
        >
          {open ? "Collapse" : "Expand"}
        </button>
      </div>
      <div
        className={cn(
          "relative mt-6 overflow-hidden [&>figure]:mt-0",
          !open && "max-h-64"
        )}
      >
        {children}
      </div>
      {!open && (
        <button
          type="button"
          onClick={() => setOpen(true)}
          className="absolute inset-x-0 -bottom-2 flex h-20 items-center justify-center rounded-b-lg bg-linear-to-b from-code/70 to-code text-sm text-muted-foreground"
        >
          Expand
        </button>
      )}
    </div>
  )
}
