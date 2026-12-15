import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/card/demo.go?raw"

export function CardPage() {
  return (
    <ComponentPage
      title="Card"
      description="Displays a card with header, content and footer."
      hero={{
        id: "demo",
        demo: "card/demo",
        source: demoSrc,
        height: 500,
        preview: (
          <div className="w-[380px] rounded-xl border bg-card py-4 text-sm ring-1 ring-foreground/10">
            <div className="space-y-1 px-4">
              <div className="flex items-center">
                <p className="text-base font-medium">Login to your account</p>
                <button className="ml-auto text-sm font-medium text-primary underline-offset-4 hover:underline">Sign Up</button>
              </div>
              <p className="text-sm text-muted-foreground">Enter your email below to login</p>
            </div>
            <div className="mt-4 space-y-4 px-4">
              <div className="space-y-2">
                <p className="text-sm font-medium">Email</p>
                <input placeholder="m@example.com" className="h-8 w-full rounded-lg border border-input px-2.5 outline-none" />
              </div>
              <div className="space-y-2">
                <div className="flex items-center">
                  <p className="text-sm font-medium">Password</p>
                  <a href="#" className="ml-auto text-sm underline-offset-4 hover:underline">Forgot your password?</a>
                </div>
                <input type="password" className="h-8 w-full rounded-lg border border-input px-2.5 outline-none" />
              </div>
            </div>
            <div className="mt-4 space-y-2 border-t bg-muted/50 p-4">
              <button className="h-9 w-full rounded-md bg-primary text-primary-foreground">Login</button>
              <button className="h-9 w-full rounded-md border bg-background">Login with Google</button>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Card(c, func() {
    components.CardHeader(c, "Login to your account", "Enter your email below")
    components.CardContent(c, func() { /* fields */ })
    components.CardFooter(c, func() { /* actions */ })
})`}
      api={[
        { name: "Card", description: <>Compose Header / Content / Footer inside the content closure.</>, rows: [["content", "func()", "—"]] },
        { name: "Header", rows: [["title", "string", '""'], ["description", "string", '""']] },
      ]}
      prev={{ title: "Calendar", to: "/docs/components/calendar" }}
      next={{ title: "Carousel", to: "/docs/components/carousel" }}
    />
  )
}