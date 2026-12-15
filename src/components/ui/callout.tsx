import * as React from "react"
import { cn } from "@/lib/utils"

// Callout: the ui.shadcn.com Callout (Alert-based note box) with the same
// rounded-2xl surface styling; pass border/bg utility classes to tint it.
export function Callout({
  className,
  children,
}: {
  className?: string
  children: React.ReactNode
}) {
  return (
    <div
      role="note"
      data-not-typeset
      className={cn(
        "relative mt-6 grid w-auto grid-cols-[0_1fr] items-start gap-y-0.5 rounded-2xl border border-surface bg-surface px-4 py-3 text-sm text-surface-foreground md:-mx-1 **:[a]:font-medium **:[a]:underline **:[a]:decoration-current/30 **:[a]:hover:decoration-current **:[code]:border",
        className
      )}
    >
      <div className="col-start-2 grid justify-items-start gap-1 text-sm text-card-foreground/80 [&_p]:leading-relaxed">
        {children}
      </div>
    </div>
  )
}
