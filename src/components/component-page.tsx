import * as React from "react"
import { Example } from "@/components/example"
import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type DocLink, type TocItem } from "@/components/docs-page"

export type DemoSpec = {
  id: string
  title?: string
  description?: React.ReactNode
  demo?: string
  source?: string
  preview?: React.ReactNode
  height?: number
  align?: "center" | "start"
  // scroll keeps the wheel inside the demo, for one whose content scrolls
  // itself; otherwise the wheel goes on to the page.
  scroll?: boolean
}

export type ApiSpec = {
  name: string
  description?: React.ReactNode
  rows: [string, string, string][]
}

// ComponentPage renders a shadcn-style docs page from a declarative spec:
// hero demo, installation, usage, example sections, API tables, pager, TOC.
export function ComponentPage({
  title,
  description,
  hero,
  usage,
  sections = [],
  api = [],
  prev,
  next,
}: {
  title: string
  description: string
  hero: DemoSpec
  usage: string
  sections?: DemoSpec[]
  api?: ApiSpec[]
  prev?: DocLink
  next?: DocLink
}) {
  const toc: TocItem[] = [
    ["installation", "Installation"],
    ["usage", "Usage"],
    ...sections.filter((s) => s.title).map((s) => [s.id, s.title!] as TocItem),
    ...(api.length ? ([["api-reference", "API Reference"]] as TocItem[]) : []),
  ]
  return (
    <DocsPage title={title} description={description} toc={toc} prev={prev} next={next}>
      <Example {...hero} height={hero.height ?? 288} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={usage} />

      {sections.map(({ title: sectionTitle, description: sectionDescription, ...spec }) => (
        <React.Fragment key={spec.id}>
          {sectionTitle && <DocHeading id={spec.id}>{sectionTitle}</DocHeading>}
          {sectionDescription && <p>{sectionDescription}</p>}
          <Example {...spec} id={sectionTitle ? `${spec.id}-example` : spec.id} />
        </React.Fragment>
      ))}

      {api.length > 0 && (
        <>
          <DocHeading id="api-reference">API Reference</DocHeading>
          {api.map((a) => (
            <React.Fragment key={a.name}>
              <h3>{a.name}</h3>
              {a.description && <p>{a.description}</p>}
              <ApiTable rows={a.rows} />
            </React.Fragment>
          ))}
        </>
      )}
    </DocsPage>
  )
}

export function ApiTable({ rows }: { rows: [string, string, string][] }) {
  return (
    <div data-slot="api-table" data-not-typeset className="mt-6 overflow-hidden rounded-2xl border">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b bg-muted/50 text-left">
            <th className="px-4 py-2.5 font-medium">Prop</th>
            <th className="px-4 py-2.5 font-medium">Type</th>
            <th className="px-4 py-2.5 font-medium">Default</th>
          </tr>
        </thead>
        <tbody className="font-mono text-xs">
          {rows.map(([prop, type, def], i) => (
            <tr key={prop + i} className={i < rows.length - 1 ? "border-b" : ""}>
              <td className="px-4 py-2.5">{prop}</td>
              <td className="px-4 py-2.5 text-muted-foreground">{type}</td>
              <td className="px-4 py-2.5">{def}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
