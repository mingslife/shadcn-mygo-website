import * as React from "react"
import { Link } from "react-router-dom"
import { ArrowLeft, ArrowRight, Check, Copy } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

export type DocLink = { title: string; to: string }
export type TocItem = [string, string]

const DocsTitleContext = React.createContext("")

export function useDocsTitle() {
  return React.useContext(DocsTitleContext)
}

// The docs page skeleton as on ui.shadcn.com: a 640px prose column with the
// title row (Copy Page, prev/next buttons), a sticky right-hand table of
// contents, and the bottom pager.
export function DocsPage({
  title,
  description,
  toc,
  prev,
  next,
  children,
}: {
  title: string
  description: React.ReactNode
  toc: TocItem[]
  prev?: DocLink
  next?: DocLink
  children: React.ReactNode
}) {
  // The tab names the page, as "Inline Citation - shadcn/ui" on ui.shadcn.com.
  React.useEffect(() => {
    document.title = `${title} - shadcn-mygo`
  }, [title])

  return (
    <div
      data-slot="docs"
      className="flex scroll-mt-24 items-stretch pb-8 text-[1.05rem] sm:text-[15px] xl:w-full"
    >
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="h-(--top-spacing) shrink-0" />
        <div className="mx-auto flex w-full max-w-160 min-w-0 flex-1 flex-col gap-6 px-4 py-6 text-foreground md:px-0 lg:py-8">
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between md:items-start">
              <h1 className="scroll-m-24 text-3xl font-semibold tracking-tight">{title}</h1>
              <div className="docs-nav flex items-center gap-2">
                <div className="hidden sm:block">
                  <CopyPage
                    title={title}
                    description={typeof description === "string" ? description : ""}
                  />
                </div>
                <div className="ml-auto flex gap-2">
                  {prev && (
                    <Button
                      variant="secondary"
                      size="icon"
                      className="extend-touch-target size-8 shadow-none md:size-7"
                      asChild
                    >
                      <Link to={prev.to}>
                        <ArrowLeft />
                        <span className="sr-only">Previous</span>
                      </Link>
                    </Button>
                  )}
                  {next && (
                    <Button
                      variant="secondary"
                      size="icon"
                      className="extend-touch-target size-8 shadow-none md:size-7"
                      asChild
                    >
                      <Link to={next.to}>
                        <span className="sr-only">Next</span>
                        <ArrowRight />
                      </Link>
                    </Button>
                  )}
                </div>
              </div>
            </div>
            <p className="text-[1.05rem] text-muted-foreground sm:text-base sm:text-balance md:max-w-[80%]">
              {description}
            </p>
          </div>
          <div data-docs-content className="typeset w-full flex-1 pb-16 sm:pb-0">
            <DocsTitleContext.Provider value={title}>{children}</DocsTitleContext.Provider>
          </div>
          <div className="hidden h-16 w-full items-center gap-2 px-4 sm:flex sm:px-0">
            {prev && (
              <Button variant="secondary" size="sm" className="shadow-none" asChild>
                <Link to={prev.to}>
                  <ArrowLeft /> {prev.title}
                </Link>
              </Button>
            )}
            {next && (
              <Button variant="secondary" size="sm" className="ml-auto shadow-none" asChild>
                <Link to={next.to}>
                  {next.title} <ArrowRight />
                </Link>
              </Button>
            )}
          </div>
        </div>
      </div>
      <div className="sticky top-[calc(var(--header-height)+1px)] z-30 ml-auto hidden h-[90svh] w-(--sidebar-width) flex-col gap-4 overflow-hidden overscroll-none pb-8 xl:flex">
        <div className="h-(--top-spacing) shrink-0" />
        {toc.length > 0 && (
          <div className="scroll-fade flex flex-col gap-8 overflow-y-auto px-8 scrollbar-none">
            <DocsTableOfContents toc={toc} />
          </div>
        )}
      </div>
    </div>
  )
}

// "Copy Page" button: copies the page text.
function CopyPage({ title, description }: { title: string; description: string }) {
  const [copied, setCopied] = React.useState(false)

  const copy = () => {
    const body = document.querySelector("[data-docs-content]") as HTMLElement | null
    const text = `# ${title}\n\n${description}\n\n${body?.innerText ?? ""}\n`
    navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <Button
      variant="secondary"
      size="sm"
      className="h-8 shadow-none md:h-7 md:text-[0.8rem]"
      onClick={copy}
    >
      {copied ? <Check /> : <Copy />}
      Copy Page
    </Button>
  )
}

// Heading with a hover "#" anchor, as mdx-components on ui.shadcn.com.
export function DocHeading({
  id,
  children,
  className,
}: {
  id: string
  children: React.ReactNode
  className?: string
}) {
  return (
    <h2 id={id} className={cn("scroll-m-24", className)}>
      <a className="group no-underline" href={`#${id}`}>
        <span className="underline-offset-4 group-hover:underline">{children}</span>
        <span aria-hidden="true" className="ml-2 text-muted-foreground opacity-0 group-hover:opacity-100">
          #
        </span>
      </a>
    </h2>
  )
}

function DocsTableOfContents({ toc }: { toc: TocItem[] }) {
  const active = useActiveHeading(toc.map(([id]) => id))
  return (
    <div className="flex flex-col gap-2 p-4 pt-0 text-sm">
      <p className="h-6 bg-background text-xs font-medium text-muted-foreground">On This Page</p>
      {toc.map(([id, label]) => (
        <a
          key={id}
          href={`#${id}`}
          data-active={active === id}
          className="text-[0.8rem] text-muted-foreground no-underline transition-colors hover:text-foreground data-[active=true]:font-medium data-[active=true]:text-foreground"
        >
          {label}
        </a>
      ))}
    </div>
  )
}

function useActiveHeading(ids: string[]) {
  const [active, setActive] = React.useState("")
  const key = ids.join(",")
  React.useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) setActive(entry.target.id)
        }
      },
      { rootMargin: "0% 0% -80% 0%" }
    )
    for (const id of key ? key.split(",") : []) {
      const el = document.getElementById(id)
      if (el) observer.observe(el)
    }
    return () => observer.disconnect()
  }, [key])
  return active
}
