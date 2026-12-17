import { type RouteSectionProps } from "@solidjs/router"
import { QueryClient, QueryClientProvider } from "@tanstack/solid-query"
import { Header } from "@rollc-ui/Header"
import Footer from "@rollc-ui/Footer"

const queryClient = new QueryClient()
const NAV_ITEMS = ["Games", "Nights", "Reviews", "Members"]

export function App(props: RouteSectionProps) {
  return (
    <div class="min-h-screen h-screen bg-bg text-ink flex-col justify-between">
      <Header items={NAV_ITEMS} />
      <main class="mx-auto max-w-page px-gutter py-14">
        <QueryClientProvider client={queryClient}>
          {props.children}
        </QueryClientProvider>
      </main>
      <Footer />
    </div>
  )
}
