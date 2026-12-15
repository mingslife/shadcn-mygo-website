import { StrictMode, useEffect } from "react"
import { createRoot } from "react-dom/client"
import { BrowserRouter, Outlet, Route, Routes, useLocation, useParams } from "react-router-dom"
import "./index.css"
import { ThemeProvider } from "@/components/theme-provider"
import { DocsLayout } from "@/components/docs-layout"
import { EmptyPage } from "@/components/docs-bits"
import { SiteHeader } from "@/components/site-header"
import { ButtonPage } from "@/pages/button"
import { ButtonGroupPage } from "@/pages/button-group"
import { LabelPage } from "@/pages/label"
import { InputPage } from "@/pages/input"
import { TextareaPage } from "@/pages/textarea"
import { CheckboxPage } from "@/pages/checkbox"
import { SwitchPage } from "@/pages/switch"
import { SeparatorPage } from "@/pages/separator"
import { BadgePage } from "@/pages/badge"
import { CardPage } from "@/pages/card"
import { SkeletonPage } from "@/pages/skeleton"
import { SpinnerPage } from "@/pages/spinner"
import { TypographyPage } from "@/pages/typography"
import { DialogPage } from "@/pages/dialog"
import { TooltipPage } from "@/pages/tooltip"
import { AlertPage } from "@/pages/alert"
import { ToastPage } from "@/pages/toast"
import { ProgressPage } from "@/pages/progress"
import { AvatarPage } from "@/pages/avatar"
import { TabsPage } from "@/pages/tabs"
import { TogglePage } from "@/pages/toggle"
import { SelectPage } from "@/pages/select"
import { RadioGroupPage } from "@/pages/radio-group"
import { SliderPage } from "@/pages/slider"
import { AccordionPage } from "@/pages/accordion"
import { AlertDialogPage } from "@/pages/alert-dialog"
import { CalendarPage } from "@/pages/calendar"
import { CollapsiblePage } from "@/pages/collapsible"
import { ComboboxPage } from "@/pages/combobox"
import { CommandPage } from "@/pages/command"
import { ContextMenuPage } from "@/pages/context-menu"
import { DatePickerPage } from "@/pages/date-picker"
import { DrawerPage } from "@/pages/drawer"
import { DropdownMenuPage } from "@/pages/dropdown-menu"
import { EmptyPage as EmptyStatePage } from "@/pages/empty"
import { FieldPage } from "@/pages/field"
import { HoverCardPage } from "@/pages/hover-card"
import { InputGroupPage } from "@/pages/input-group"
import { NativeSelectPage } from "@/pages/native-select"
import { PopoverPage } from "@/pages/popover"
import { ScrollAreaPage } from "@/pages/scroll-area"
import { SheetPage } from "@/pages/sheet"
import { ToggleGroupPage } from "@/pages/toggle-group"
import { AspectRatioPage } from "@/pages/aspect-ratio"
import { BreadcrumbPage } from "@/pages/breadcrumb"
import { DirectionPage } from "@/pages/direction"
import { ItemPage } from "@/pages/item"
import { KbdPage } from "@/pages/kbd"
import { MenubarPage } from "@/pages/menubar"
import { NavigationMenuPage } from "@/pages/navigation-menu"
import { PaginationPage } from "@/pages/pagination"
import { ResizablePage } from "@/pages/resizable"
import { SidebarPage } from "@/pages/sidebar"
import { TablePage } from "@/pages/table"
import { AttachmentPage } from "@/pages/attachment"
import { BubblePage } from "@/pages/bubble"
import { CarouselPage } from "@/pages/carousel"
import { ChartPage } from "@/pages/chart"
import { CodeBlockPage } from "@/pages/code-block"
import { DataTablePage } from "@/pages/data-table"
import { InputOTPPage } from "@/pages/input-otp"
import { MarkerPage } from "@/pages/marker"
import { MessagePage } from "@/pages/message"
import { MessageScrollerPage } from "@/pages/message-scroller"
import { QuestionnairePage } from "@/pages/questionnaire"
import { TracePage } from "@/pages/trace"
import { HomePage } from "@/pages/home"
import { IntroductionPage } from "@/pages/introduction"
import { ComponentsPage } from "@/pages/components"
import { InstallationPage } from "@/pages/installation"
import { DarkModePage } from "@/pages/dark-mode"
import { ThemingPage } from "@/pages/theming"

const pages: Record<string, () => React.ReactElement> = {
  button: ButtonPage,
  "button-group": ButtonGroupPage,
  label: LabelPage,
  input: InputPage,
  textarea: TextareaPage,
  checkbox: CheckboxPage,
  switch: SwitchPage,
  separator: SeparatorPage,
  badge: BadgePage,
  card: CardPage,
  skeleton: SkeletonPage,
  spinner: SpinnerPage,
  typography: TypographyPage,
  dialog: DialogPage,
  tooltip: TooltipPage,
  alert: AlertPage,
  toast: ToastPage,
  progress: ProgressPage,
  avatar: AvatarPage,
  tabs: TabsPage,
  toggle: TogglePage,
  select: SelectPage,
  "radio-group": RadioGroupPage,
  slider: SliderPage,
  accordion: AccordionPage,
  "alert-dialog": AlertDialogPage,
  calendar: CalendarPage,
  collapsible: CollapsiblePage,
  combobox: ComboboxPage,
  command: CommandPage,
  "context-menu": ContextMenuPage,
  "date-picker": DatePickerPage,
  drawer: DrawerPage,
  "dropdown-menu": DropdownMenuPage,
  empty: EmptyStatePage,
  field: FieldPage,
  "hover-card": HoverCardPage,
  "input-group": InputGroupPage,
  "native-select": NativeSelectPage,
  popover: PopoverPage,
  "scroll-area": ScrollAreaPage,
  sheet: SheetPage,
  "toggle-group": ToggleGroupPage,
  "aspect-ratio": AspectRatioPage,
  breadcrumb: BreadcrumbPage,
  direction: DirectionPage,
  item: ItemPage,
  kbd: KbdPage,
  menubar: MenubarPage,
  "navigation-menu": NavigationMenuPage,
  pagination: PaginationPage,
  resizable: ResizablePage,
  sidebar: SidebarPage,
  table: TablePage,
  attachment: AttachmentPage,
  bubble: BubblePage,
  carousel: CarouselPage,
  chart: ChartPage,
  "code-block": CodeBlockPage,
  "data-table": DataTablePage,
  "input-otp": InputOTPPage,
  marker: MarkerPage,
  message: MessagePage,
  "message-scroller": MessageScrollerPage,
  questionnaire: QuestionnairePage,
  trace: TracePage,
}

function ComponentPage() {
  const { slug } = useParams()
  const Page = pages[slug ?? ""]
  if (Page) return <Page />
  const title = (slug ?? "")
    .split("-")
    .map((w) => w[0]?.toUpperCase() + w.slice(1))
    .join(" ")
  return <EmptyPage title={title || "Components"} />
}

// Header-only shell for pages outside the docs sidebar.
function SiteShell() {
  return (
    <div data-slot="layout" className="relative z-10 flex min-h-svh flex-col bg-background">
      <SiteHeader />
      <main className="flex min-h-0 flex-1 flex-col">
        <div className="mx-auto w-full max-w-160 px-4">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

// Reset the window scroll on route changes so every page starts at the top.
function ScrollToTop() {
  const { pathname } = useLocation()
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [pathname])
  return null
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ThemeProvider>
      <BrowserRouter>
        <ScrollToTop />
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/docs" element={<DocsLayout />}>
            <Route index element={<IntroductionPage />} />
            <Route path="installation" element={<InstallationPage />} />
            <Route path="theming" element={<ThemingPage />} />
            <Route path="dark-mode" element={<DarkModePage />} />
            <Route path="components" element={<ComponentsPage />} />
            <Route path="components/:slug" element={<ComponentPage />} />
          </Route>
          <Route element={<SiteShell />}>
            <Route path="/blocks" element={<EmptyPage title="Blocks" />} />
            <Route path="/charts" element={<EmptyPage title="Charts" />} />
            <Route path="/typeset" element={<EmptyPage title="Typeset" />} />
            <Route path="/create" element={<EmptyPage title="Create" />} />
            <Route path="*" element={<EmptyPage title="Not Found" />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </ThemeProvider>
  </StrictMode>
)