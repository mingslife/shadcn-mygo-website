import { ChevronDown, ChevronLeft, ChevronRight, MoreHorizontal } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/pagination/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["simple", "Simple"],
  ["icons-only", "Icons Only"],
  ["link-component", "Link component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
  ["changelog", "Changelog"],
]

function PgLink({ children, active = false }: { children: React.ReactNode; active?: boolean }) {
  return (
    <a
      href="#"
      onClick={(e) => e.preventDefault()}
      aria-current={active ? "page" : undefined}
      className={cn(
        "inline-flex size-8 shrink-0 items-center justify-center rounded-lg text-sm font-medium transition-colors",
        active ? "border border-input bg-background" : "hover:bg-muted"
      )}
    >
      {children}
    </a>
  )
}

function PgPrevious({ children = "Previous", rtl = false }: { children?: React.ReactNode; rtl?: boolean }) {
  return (
    <a
      href="#"
      onClick={(e) => e.preventDefault()}
      className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg pl-1.5 pr-2.5 text-sm font-medium transition-colors hover:bg-muted"
    >
      <ChevronLeft className={cn("size-4", rtl && "rotate-180")} />
      {children}
    </a>
  )
}

function PgNext({ children = "Next", rtl = false }: { children?: React.ReactNode; rtl?: boolean }) {
  return (
    <a
      href="#"
      onClick={(e) => e.preventDefault()}
      className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg pl-2.5 pr-1.5 text-sm font-medium transition-colors hover:bg-muted"
    >
      {children}
      <ChevronRight className={cn("size-4", rtl && "rotate-180")} />
    </a>
  )
}

function PgEllipsis() {
  return (
    <span aria-hidden className="flex size-8 shrink-0 items-center justify-center">
      <MoreHorizontal className="size-4" />
    </span>
  )
}

function Pg({ children }: { children: React.ReactNode }) {
  return (
    <nav role="navigation" aria-label="pagination" className="mx-auto flex w-full justify-center">
      <div className="flex items-center gap-0.5">{children}</div>
    </nav>
  )
}

export function PaginationPage() {
  return (
    <DocsPage
      title="Pagination"
      description="Pagination with page navigation, next and previous links."
      toc={toc}
      prev={{ title: "Navigation Menu", to: "/docs/components/navigation-menu" }}
      next={{ title: "Popover", to: "/docs/components/popover" }}
    >
      <Example
        id="demo"
        demo="pagination/demo"
        source={demoSrc}
        height={160}
        preview={
          <Pg>
            <PgPrevious />
            <PgLink>1</PgLink>
            <PgLink active>2</PgLink>
            <PgLink>3</PgLink>
            <PgEllipsis />
            <PgNext />
          </Pg>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.PaginationRoot(c, func() {
    components.PaginationContent(c, func() {
        components.PaginationItem(c, func() {
            components.PaginationPrevious(c, "Previous")
        })
        components.PaginationItem(c, func() {
            components.PaginationLink(c, "1", components.PaginationLinkProps{})
        })
        components.PaginationItem(c, func() {
            components.PaginationLink(c, "2", components.PaginationLinkProps{Active: true})
        })
        components.PaginationItem(c, func() {
            components.PaginationLink(c, "3", components.PaginationLinkProps{})
        })
        components.PaginationItem(c, func() {
            components.PaginationEllipsis(c)
        })
        components.PaginationItem(c, func() {
            components.PaginationNext(c, "Next")
        })
    })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Pagination</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.PaginationRoot
└── components.PaginationContent
    ├── components.PaginationItem
    │   └── components.PaginationPrevious
    ├── components.PaginationItem
    │   └── components.PaginationLink
    ├── components.PaginationItem
    │   └── components.PaginationEllipsis
    └── components.PaginationItem
        └── components.PaginationNext`}
      />

      <DocHeading id="simple">Simple</DocHeading>
      <p>A simple pagination with only page numbers.</p>
      <Example
        id="simple-example"
        demo="pagination/simple"
        source={demoSrc}
        height={160}
        preview={
          <Pg>
            <PgLink>1</PgLink>
            <PgLink active>2</PgLink>
            <PgLink>3</PgLink>
            <PgLink>4</PgLink>
            <PgLink>5</PgLink>
          </Pg>
        }
      />

      <DocHeading id="icons-only">Icons Only</DocHeading>
      <p>
        Use just the previous and next buttons without page numbers. This is useful for data tables with a rows per page
        selector.
      </p>
      <Example
        id="icons-only-example"
        demo="pagination/icons-only"
        source={demoSrc}
        height={320}
        // The rows-per-page popup may need to scroll: keep the wheel in the demo.
        scroll
        preview={
          <div className="flex w-full items-center justify-between gap-4">
            <div className="flex items-center gap-2">
              <span className="text-sm font-medium">Rows per page</span>
              <span className="flex h-8 w-20 items-center justify-between rounded-lg border border-input px-2.5 text-sm">
                25
                <ChevronDown className="size-4 text-muted-foreground" />
              </span>
            </div>
            <Pg>
              <PgPrevious />
              <PgNext />
            </Pg>
          </div>
        }
      />

      <DocHeading id="link-component">Link component</DocHeading>
      <p>
        Set <code>Href</code> on a link to open a url from your routing library, as the <code>render</code> prop on{" "}
        <code>PaginationLink</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`components.PaginationLink(c, "1", components.PaginationLinkProps{
    Href: "/invoices?page=1",
})`}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the pagination in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support. The
        chevrons mirror themselves in RTL.
      </p>
      <Example
        id="rtl-example"
        demo="pagination/rtl"
        source={demoSrc}
        height={160}
        preview={
          <div dir="rtl">
            <Pg>
              <PgPrevious rtl>السابق</PgPrevious>
              <PgLink>١</PgLink>
              <PgLink active>٢</PgLink>
              <PgLink>٣</PgLink>
              <PgEllipsis />
              <PgNext rtl>التالي</PgNext>
            </Pg>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>PaginationRoot / PaginationContent / PaginationItem</h3>
      <p>
        <code>PaginationRoot(c, content func())</code> draws the centered navigation bar, <code>PaginationContent(c,
        content func())</code> the row of items, and <code>PaginationItem(c, content func())</code> wraps one entry.
      </p>
      <h3>PaginationLink</h3>
      <p>
        <code>PaginationLink(c, label string, PaginationLinkProps) ui.Element</code> draws one page link: a ghost icon
        button, outlined and marked current when <code>Active</code>.
      </p>
      <ApiTable
        rows={[
          ["label", "string", "—"],
          ["Active", "bool", "false"],
          ["Href", "string", `""`],
        ]}
      />
      <h3>PaginationPrevious / PaginationNext</h3>
      <p>
        <code>PaginationPrevious(c, text string)</code> and <code>PaginationNext(c, text string)</code> draw the step
        controls with their chevrons. An empty text uses "Previous" and "Next"; the chevrons mirror in RTL.
      </p>
      <h3>PaginationEllipsis</h3>
      <p>
        <code>PaginationEllipsis(c)</code> draws the dots between page links, hidden from assistive technology.
      </p>
      <h3>Pagination</h3>
      <p>
        <code>Pagination(c, page *int, count int, PaginationProps)</code> composes the controls from a 1-based page
        flag and page count, writing the page clicked back into <code>page</code>.
      </p>
      <ApiTable
        rows={[
          ["page", "*int", "—"],
          ["count", "int", "—"],
          ["Siblings", "int", "1"],
        ]}
      />

      <DocHeading id="changelog">Changelog</DocHeading>
      <h3>RTL Support</h3>
      <p>
        The <code>text</code> argument of <code>PaginationPrevious</code> and <code>PaginationNext</code> localizes the
        step labels, and the chevrons mirror in RTL: pass the translated text and numerals inside a right-to-left{" "}
        <code>DirectionProvider</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`components.PaginationPrevious(c, "السابق")
components.PaginationNext(c, "التالي")`}
      />
    </DocsPage>
  )
}
