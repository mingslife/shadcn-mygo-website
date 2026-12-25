import { useState } from "react"
import { ChevronLeft, ChevronRight, MoreHorizontal } from "lucide-react"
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
      aria-label="Go to previous page"
      className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg pl-1.5 pr-2.5 text-sm font-medium transition-colors hover:bg-muted"
    >
      <ChevronLeft className={cn("size-4", rtl && "rotate-180")} />
      <span className="hidden sm:block">{children}</span>
    </a>
  )
}

function PgNext({ children = "Next", rtl = false }: { children?: React.ReactNode; rtl?: boolean }) {
  return (
    <a
      href="#"
      onClick={(e) => e.preventDefault()}
      aria-label="Go to next page"
      className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg pl-2.5 pr-1.5 text-sm font-medium transition-colors hover:bg-muted"
    >
      <span className="hidden sm:block">{children}</span>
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

function RTLPreview() {
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const [previous, next, numbers] = {
    en: ["Previous", "Next", ["1", "2", "3"]],
    ar: ["السابق", "التالي", ["١", "٢", "٣"]],
    he: ["הקודם", "הבא", ["1", "2", "3"]],
  }[language] as [string, string, string[]]
  const rtl = language !== "en"
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "en" | "ar" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div dir={rtl ? "rtl" : "ltr"} className="flex flex-1 items-center justify-center">
        <Pg>
          <PgPrevious rtl={rtl}>{previous}</PgPrevious>
          {numbers.map((number, i) => <PgLink key={number} active={i === 1}>{number}</PgLink>)}
          <PgEllipsis />
          <PgNext rtl={rtl}>{next}</PgNext>
        </Pg>
      </div>
    </div>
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
        code={`components.PaginationRoot(func() {
    components.PaginationContent(func() {
        components.PaginationItem(func() {
            components.PaginationPrevious("Previous")
        })
        components.PaginationItem(func() {
            components.PaginationLink("1", components.PaginationLinkProps{})
        })
        components.PaginationItem(func() {
            components.PaginationLink("2", components.PaginationLinkProps{Active: true})
        })
        components.PaginationItem(func() {
            components.PaginationLink("3", components.PaginationLinkProps{})
        })
        components.PaginationItem(func() {
            components.PaginationEllipsis()
        })
        components.PaginationItem(func() {
            components.PaginationNext("Next")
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
          <div className="flex items-center justify-between gap-4">
            <div className="flex items-center gap-2">
              <label htmlFor="pagination-rows-per-page" className="whitespace-nowrap text-sm font-medium">Rows per page</label>
              <select id="pagination-rows-per-page" defaultValue="25" className="h-8 w-20 rounded-lg border border-input bg-background px-2.5 text-sm">
                {["10", "25", "50", "100"].map((value) => <option key={value} value={value}>{value}</option>)}
              </select>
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
        Set <code>Href</code> on a link to open a URL. Integrating a client-side router requires application-specific handling.
      </p>
      <CodeBlock
        lang="go"
        code={`components.PaginationLink("1", components.PaginationLinkProps{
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
        height={288}
        preview={<RTLPreview />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>PaginationRoot / PaginationContent / PaginationItem</h3>
      <p>
        <code>PaginationRoot(content func())</code> draws the centered navigation bar, <code>PaginationContent(content func())</code> the row of items, and <code>PaginationItem(content func())</code> wraps one entry.
      </p>
      <h3>PaginationLink</h3>
      <p>
        <code>PaginationLink(label string, PaginationLinkProps) ui.Element</code> draws one page link: a ghost icon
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
        <code>PaginationPrevious(text string)</code> and <code>PaginationNext(text string)</code> draw the step
        controls with their chevrons. An empty text uses "Previous" and "Next"; the chevrons mirror in RTL.
      </p>
      <h3>PaginationEllipsis</h3>
      <p>
        <code>PaginationEllipsis()</code> draws the dots between page links, hidden from assistive technology.
      </p>
      <h3>Pagination</h3>
      <p>
        <code>Pagination(page *ui.Signal[int], count int, PaginationProps)</code> composes the controls from a 1-based page
        signal and page count, writing the page clicked back into <code>page</code>.
      </p>
      <ApiTable
        rows={[
          ["page", "*ui.Signal[int]", "—"],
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
        code={`components.PaginationPrevious("السابق")
components.PaginationNext("التالي")`}
      />
    </DocsPage>
  )
}
