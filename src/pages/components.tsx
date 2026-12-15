import { Link } from "react-router-dom"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { components, componentTitle } from "@/components/site-sidebar"

const toc: TocItem[] = [["all-components", "All Components"]]

const listClass =
  "mt-8 grid grid-cols-2 gap-4 md:grid-cols-3 md:gap-x-8 lg:gap-x-16 lg:gap-y-6 xl:gap-x-20"
const linkClass =
  "inline-flex items-center gap-2 text-lg font-medium underline-offset-4 hover:underline md:text-base"

// Components is the docs index of all components, as on ui.shadcn.com.
export function ComponentsPage() {
  return (
    <DocsPage
      title="Components"
      description="Here you can find all the components available in the library. We are working on adding more components."
      toc={toc}
      next={{ title: "Accordion", to: "/docs/components/accordion" }}
    >
      <DocHeading id="all-components">All Components</DocHeading>
      <ComponentLinks slugs={components} />
    </DocsPage>
  )
}

function ComponentLinks({ slugs }: { slugs: string[] }) {
  return (
    <div data-not-typeset className={listClass}>
      {slugs.map((slug) => (
        <Link key={slug} to={`/docs/components/${slug}`} className={linkClass}>
          {componentTitle(slug)}
        </Link>
      ))}
    </div>
  )
}
