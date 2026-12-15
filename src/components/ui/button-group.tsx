import { cn } from "@/lib/utils"
import { buttonVariants } from "@/components/ui/button"
import type { VariantProps } from "class-variance-authority"

function ButtonGroup({
  className,
  orientation = "horizontal",
  ...props
}: React.ComponentProps<"div"> & {
  orientation?: "horizontal" | "vertical"
}) {
  return (
    <div
      role="group"
      data-slot="button-group"
      data-orientation={orientation}
      className={cn(
        "flex w-fit items-stretch [&>*]:focus-visible:relative [&>*]:focus-visible:z-10",
        orientation === "horizontal"
          ? "[&>*]:rounded-r-none [&>*~*]:rounded-l-none [&>*~*]:border-l-0 [&>*:last-child]:rounded-r-md"
          : "flex-col [&>*]:rounded-b-none [&>*~*]:rounded-t-none [&>*~*]:border-t-0 [&>*:last-child]:rounded-b-md",
        "has-[>[data-slot=button-group]]:gap-2 [&>[data-slot=button-group]>:last-child]:rounded-r-md",
        className
      )}
      {...props}
    />
  )
}

function ButtonGroupText({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="button-group-text"
      className={cn(
        "flex items-center gap-2 rounded-md border bg-muted px-2.5 text-sm font-medium [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4",
        className
      )}
      {...props}
    />
  )
}

function ButtonGroupSeparator({
  className,
  orientation = "vertical",
  ...props
}: React.ComponentProps<"div"> & {
  orientation?: "horizontal" | "vertical"
}) {
  return (
    <div
      role="separator"
      data-slot="button-group-separator"
      className={cn(
        "relative self-stretch bg-input",
        orientation === "vertical" ? "my-px w-px" : "mx-px h-px",
        className
      )}
      {...props}
    />
  )
}

export { ButtonGroup, ButtonGroupSeparator, ButtonGroupText, buttonVariants }
export type { VariantProps }