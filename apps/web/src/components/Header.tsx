import { For } from "solid-js"
import { Meeple } from "@rollc-ui/Meeple"
import { Button } from "@rollc-ui/Button"
import { ThemeSwitch, type Mode } from "@rollc-ui/ThemeSwitch"

export type HeaderProps = {
  items: string[]
  mode?: Mode
  onModeChange?: (m: Mode) => void
}

/** Site header: mark + wordmark, nav words, theme switch, join button. */
export function Header(props: HeaderProps) {
  return (
    <header class="flex items-center justify-between px-gutter pt-12 pb-4 mb-8 border-b-amber-950 border-b solid">
      <a href="/" class="flex items-center gap-3 text-ink hover:text-ink">
        <Meeple size={30} class="text-accent" />
        <span class="font-display text-[22px] tracking-[-.01em]">RollCall</span>
      </a>
      <nav class="flex items-center gap-7.5 text-small text-dim">
        <For each={props.items}>
          {(it) => (
            <a href="#" class="text-dim hover:text-ink">
              {it}
            </a>
          )}
        </For>
        <ThemeSwitch value={props.mode ?? 'beige'} onChange={props.onModeChange} />
        <Button disabled>Join the club</Button>
      </nav>
    </header>
  )
}
