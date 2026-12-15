import * as React from "react"
import { ChevronDown } from "lucide-react"
import { cn } from "@/lib/utils"

// Minimal shadcn-style Accordion (single, collapsible) without Radix:
// new-york-v4 trigger/content styling, enough for prose pages like Introduction.

type AccordionContextValue = {
  open: string | null
  toggle: (value: string) => void
}

const AccordionContext = React.createContext<AccordionContextValue | null>(null)

function Accordion({
  className,
  children,
  // mirrors shadcn's API; only single collapsible is needed here
  type: _type,
  collapsible: _collapsible,
}: {
  className?: string
  children?: React.ReactNode
  type?: "single" | "multiple"
  collapsible?: boolean
}) {
  const [open, setOpen] = React.useState<string | null>(null)
  const value = React.useMemo<AccordionContextValue>(
    () => ({
      open,
      toggle: (v) => setOpen((cur) => (cur === v ? null : v)),
    }),
    [open]
  )
  return (
    <AccordionContext.Provider value={value}>
      <div data-slot="accordion" className={className}>
        {children}
      </div>
    </AccordionContext.Provider>
  )
}

const ItemValueContext = React.createContext<string>("")

function AccordionItem({
  className,
  value,
  children,
}: {
  className?: string
  value: string
  children?: React.ReactNode
}) {
  const ctx = React.useContext(AccordionContext)
  const open = ctx?.open === value
  return (
    <ItemValueContext.Provider value={value}>
      <div
        data-slot="accordion-item"
        data-state={open ? "open" : "closed"}
        className={cn("border-b last:border-b-0", className)}
      >
        {children}
      </div>
    </ItemValueContext.Provider>
  )
}

function AccordionTrigger({
  className,
  children,
}: {
  className?: string
  children?: React.ReactNode
}) {
  const ctx = React.useContext(AccordionContext)
  const value = React.useContext(ItemValueContext)
  const open = ctx?.open === value
  return (
    <header className="flex">
      <button
        type="button"
        data-slot="accordion-trigger"
        data-state={open ? "open" : "closed"}
        aria-expanded={open}
        onClick={() => ctx?.toggle(value)}
        className={cn(
          "flex flex-1 items-start justify-between gap-4 rounded-md py-4 text-left text-sm font-medium transition-all outline-none hover:underline focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50",
          className
        )}
      >
        {children}
        <ChevronDown
          className={cn(
            "pointer-events-none size-4 shrink-0 translate-y-0.5 text-muted-foreground transition-transform duration-200",
            open && "rotate-180"
          )}
        />
      </button>
    </header>
  )
}

function AccordionContent({
  className,
  children,
}: {
  className?: string
  children?: React.ReactNode
}) {
  const ctx = React.useContext(AccordionContext)
  const value = React.useContext(ItemValueContext)
  const open = ctx?.open === value
  if (!open) return null
  return (
    <div
      data-slot="accordion-content"
      data-state="open"
      className="overflow-hidden text-sm"
    >
      <div className={cn("pt-0 pb-4", className)}>{children}</div>
    </div>
  )
}

export { Accordion, AccordionItem, AccordionTrigger, AccordionContent }
