import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/pagination/demos.go?raw"

export function PaginationPage() {
  return (
    <ComponentPage
      title="Pagination"
      description="Pagination with page navigation, next and previous links."
      hero={{
        id: "demo",
        demo: "pagination/demo",
        source: demoSrc,
        height: 160,
        preview: (
          <div className="flex items-center gap-0.5 text-sm">
            <span className="px-3 py-1.5 text-muted-foreground">Previous</span>
            {["1", "2", "3", "…", "10"].map((n) => (
              <span
                key={n}
                className={
                  n === "2"
                    ? "flex size-8 items-center justify-center rounded-md border"
                    : "flex size-8 items-center justify-center text-muted-foreground"
                }
              >
                {n}
              </span>
            ))}
            <span className="px-3 py-1.5 text-muted-foreground">Next</span>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var page = 1
components.Pagination(c, &page, 10, components.PaginationProps{})   // writes the page clicked`}
      sections={[
        {
          id: "short",
          title: "Short Trail",
          description: <>With few pages the trail shows every one and no ellipsis.</>,
          demo: "pagination/short",
          source: demoSrc,
          height: 120,
          preview: (
            <div className="flex items-center gap-0.5 text-sm">
              {["1", "2", "3", "4"].map((n) => (
                <span key={n} className="flex size-8 items-center justify-center text-muted-foreground">
                  {n}
                </span>
              ))}
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Pagination",
          description: (
            <>
              Draws the pages of <code>count</code>, marking <code>*page</code> current and writing
              the page clicked into it. The first, the last and those within{" "}
              <code>Siblings</code> of the current one show, with "…" where the rest would be.
            </>
          ),
          rows: [
            ["page", "*int", "—"],
            ["count", "int", "—"],
            ["Siblings", "int", "1"],
          ],
        },
      ]}
      prev={{ title: "Navigation Menu", to: "/docs/components/navigation-menu" }}
      next={{ title: "Popover", to: "/docs/components/popover" }}
    />
  )
}
