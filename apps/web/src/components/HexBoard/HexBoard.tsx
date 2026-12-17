import { createMemo, For, splitProps, type JSX } from "solid-js"
import { cx } from "@rollc-util/cx"
import { HexTile, type HexTileProps } from "./HexTile"

export type HexBoardProps = JSX.HTMLAttributes<HTMLDivElement> & {
  /** rows of tile props; children of a tile go in `children` */
  rows: HexTileProps[]
}
 
type Cell = { row: number; col: number; ring: number }

function* ringWalk(n: number): Generator<Cell> {
  const c = (n - 1) / 2
  yield { row: c, col: c, ring: 0 }

  for (let r = 1; r <= c; r++) {
    const top = c - r, bot = c + r, left = c - r, right = c + r
    for (let col = right; col >= left; col--)     yield { row: top, col, ring: r }
    for (let row = top + 1; row <= bot; row++)    yield { row, col: left, ring: r }
    for (let col = left + 1; col <= right; col++) yield { row: bot, col, ring: r }
    for (let row = bot - 1; row > top; row--)     yield { row, col: right, ring: r }
  }
}

const FILLER = ["forest", "mountain", "plain"]
const pick = () => FILLER[Math.floor(Math.random() * FILLER.length)]
// will generate hexes that contain stereotypical board game hexes (Forest Mountain, etc). So assumes there will be 
//  9 hexes that are filled in and front and center for the user. The hexes will then have a higher opacity as you 
//  get away from the center
function generateMatrix(rows: HexTileProps[], n = 5): HexTileProps[][] {
  const core = rows.slice(0, 9);
  const len = core.length;
  const matrix: HexTileProps[][] = Array.from({ length: n }, () => new Array(n))
  let placed = 0;

  for (const { row, col, ring } of ringWalk(n)) {
    if (ring <= 1) {
      // @ts-ignore
      matrix[row][col] = placed < len ? core[placed] : { kind: pick() ?? "forest" };
      placed++;
    } else {
      matrix[row]![col] = { kind: "empty" }
    }
  }
  return matrix;
}
// "board-fade",

/** Tessellated pointy-top board. Odd rows auto-shift half a hex. */
export function HexBoard(props: HexBoardProps) {
  const [board, rest] = splitProps(props, ["rows", "class"])
  const hexBoard = createMemo(() => generateMatrix(board.rows), board.rows);
  return (
    <div class={cx("inline-block", board.class)} {...rest}>
      <For each={hexBoard()}>
        {(row, i) => (
          <div
            class={cx(
              "flex",
              i() % 2 == 0 ? "hex-row" : "hex-row-shift",
            )}
          >
            <For each={row}>{(tile) => <HexTile {...tile} />}</For>
          </div>
        )}
      </For>
    </div>
  )
}
