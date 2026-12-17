import { HexBoard, type HexTileProps } from "./HexBoard";


const MENU_OPTIONS: HexTileProps[] = [
  {
    kind: "nav",
  }
]

export function LandingHero() {
  return (
      <div class="flex gap-0.5">
        <div class="flex-col gap-1 p-1.5">
        <p class="eyebrow text-accent">On the table</p>
        <p class="mt-6 max-w-[52ch] text-lead text-dim">
          Track what the shelf is worth, argue about the endgame scoring, and know
          when the next night is.
        </p>
        </div>
        <div class="flex-col p-2 w-[50%]">
          <HexBoard rows={MENU_OPTIONS} />
        </div>
      </div>
  )
}
