import { HexBoard, HexTile, type HexKind } from "@rollc-ui/HexBoard";
import { Input } from "@rollc-ui/Input";
import { createSignal } from "solid-js";

function Tmp__HexViewer() {
  const [kind, setKind] = createSignal<HexKind>("nav");
  return <div class="card w-full p-2 flex flex-col bg-surface">
    <div class="w-fit p-1">
      <Input label="Hex Type</" onChange={(e) => setKind(e.currentTarget.value as HexKind)} />
    </div>
    <div class="p-2 bg-surface-2">
      <HexTile kind={kind()} />
    </div>
  </div>
}

function Tmp__HexBoardViewere() {
  return <HexBoard />
}

export default function ComponentViewer() {
  const components = [Tmp__HexViewer];
  return <div class="bg-surface rounded-sm border border-accent flex flex-col gap-1">
    {components.map(Elem => <Elem />)}
  </div>;
}
