import { cx } from "@rollc-util/cx";
import { createMemo, For } from "solid-js";
import { HexTile } from "./HexTile";

const HEX_BG_MAX_COUNT = Array.from({length: 5}, () => Array.from({length: 5}, (_, i) => i + 1));

export function HexBackground(props: { clazz: string }) {
  return (
    <div class={cx("inline-block", props.clazz)}>
      <For each={HEX_BG_MAX_COUNT}>
        {(row, i) => (
          <div
            class={cx(
              "flex hex-bg",
              i() % 2 == 0 ? "hex-row" : "hex-row-shift",
            )}
          >
            <For each={row}>{() => <HexTile />}</For>
          </div>
        )}
      </For>
    </div>
  )
}
