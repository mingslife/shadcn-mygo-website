import { Outlet } from "react-router-dom"
import { SiteHeader } from "@/components/site-header"
import { SiteSidebar } from "@/components/site-sidebar"

export function DocsLayout() {
  return (
    <div data-slot="layout" className="relative z-10 flex min-h-svh flex-col bg-background">
      <SiteHeader />
      <main className="flex min-h-0 flex-1 flex-col">
        <div className="container-wrapper flex flex-1 flex-col px-2">
          <div className="flex min-h-min flex-1 items-start px-0 lg:grid lg:grid-cols-[var(--sidebar-width)_minmax(0,1fr)]">
            <SiteSidebar />
            <div className="h-full w-full">
              <Outlet />
            </div>
          </div>
        </div>
      </main>
    </div>
  )
}
