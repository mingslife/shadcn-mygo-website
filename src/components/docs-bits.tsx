import { DocsPage } from "@/components/docs-page"

export function EmptyPage({ title }: { title: string }) {
  return (
    <DocsPage title={title} description="This page is not implemented yet." toc={[]}>
      <p>This page is not implemented yet.</p>
    </DocsPage>
  )
}
