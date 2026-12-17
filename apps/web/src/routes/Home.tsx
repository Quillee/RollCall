import { Match, Switch } from "solid-js"
import { useQuery } from "@tanstack/solid-query"
import { Meeple } from "@rollc-ui/Meeple"
import fetchHealth from "../api/health";
import { LandingHero } from "@rollc-ui/LandingHero";
import { Header } from "@rollc-ui/Header";

export function Home() {
  const results = useQuery(() => ({
    queryKey: ['getHealth'],
    queryFn: fetchHealth
  }));

  return (
    <section class="animate-fade-up flex-col justify-between h-full">
      <Switch>
        <Match when={results.isPending}>
          <Meeple />
        </Match>
        <Match when={results.data}>
          <LandingHero />
          <div>
            ck and bump other snails to ck and bump other snails to win thiswin this
          </div>
        </Match>
        <Match when={results.isError}>
          <span>
          fasndflkasn
            {results.status ?? ''}
          </span>
        </Match>
      </Switch>
    </section>
  )
}
